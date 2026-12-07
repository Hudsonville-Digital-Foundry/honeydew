// Package actions holds the operations several handlers share.
package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"honeydew/models"
)

// Outcome is what someone says about work they finished.
type Outcome struct {
	On        date.Date
	Body      *string
	CostCents *int64
	PersonID  *int64
}

// CompleteUpkeep writes the upkeep into the timeline and sets when it's due again.
func CompleteUpkeep(ctx context.Context, upkeep *models.Upkeep, outcome Outcome) (models.Entry, error) {
	entry := models.Entry{}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		entry = models.Entry{
			Kind: models.EntryUpkeep, Title: upkeep.Name,
			ThingID: upkeep.ThingID, PlaceID: upkeep.PlaceID, UpkeepID: &upkeep.ID, WasDueOn: new(upkeep.DueOn),
		}
		if err := record(ctx, &entry, outcome); err != nil {
			return err
		}

		// Logging something from years ago mustn't move a newer date back...
		if upkeep.LastDoneOn != nil && outcome.On.Before(*upkeep.LastDoneOn) {
			return nil
		}

		return model.Update(ctx, upkeep, db.Values{
			"last_done_on": &outcome.On,
			"due_on":       upkeep.NextAfter(outcome.On),
		})
	})

	return entry, err
}

// DeleteEntry removes an entry. When it's the latest time an upkeep was done, the upkeep goes back
// to when it was due before.
func DeleteEntry(ctx context.Context, entry *models.Entry) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Delete(ctx, entry); err != nil {
			return err
		}
		if entry.UpkeepID == nil || entry.WasDueOn == nil {
			return nil
		}

		upkeep, err := models.Mine[models.Upkeep](ctx).WhereEq("id", *entry.UpkeepID).First(ctx)
		if err != nil {
			return err
		}
		if upkeep.LastDoneOn == nil || *upkeep.LastDoneOn != entry.HappenedOn {
			return nil
		}

		upkeep.LastDoneOn, err = models.Mine[models.Entry](ctx).WhereEq("upkeep_id", upkeep.ID).Max[*date.Date](ctx, "happened_on")
		if err != nil {
			return err
		}
		upkeep.DueOn = *entry.WasDueOn

		return model.Save(ctx, &upkeep)
	})
}

// FinishJob writes the job into the timeline and closes it.
func FinishJob(ctx context.Context, job *models.Job, outcome Outcome) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if outcome.PersonID == nil {
			outcome.PersonID = job.PersonID
		}
		entry := models.Entry{
			Kind: models.EntryJob, Title: job.Name,
			ThingID: job.ThingID, PlaceID: job.PlaceID, JobID: &job.ID,
		}
		if err := record(ctx, &entry, outcome); err != nil {
			return err
		}

		return model.Update(ctx, job, db.Values{
			"stage": models.StageDone, "finished_on": &outcome.On, "waiting_on": nil,
		})
	})
}

func record(ctx context.Context, entry *models.Entry, outcome Outcome) error {
	entry.HouseID = models.CurrentHouse(ctx).ID
	entry.HappenedOn = outcome.On
	entry.Body = outcome.Body
	entry.CostCents = outcome.CostCents
	entry.PersonID = outcome.PersonID
	if user := models.CurrentUser(ctx); user != nil {
		entry.RecordedBy = &user.Name
	}

	return model.Create(ctx, entry)
}
