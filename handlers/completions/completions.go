// Package completions marks work done: an upkeep for this time round, or a job for good.
package completions

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/actions"
	"honeydew/models"
)

type Form struct {
	On        *date.Date `json:"on"`
	Body      *string    `json:"body"`
	CostCents *int64     `json:"cost_cents"`
	PersonID  *int64     `json:"person_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Max(10000)),
		rule.Field(&f.CostCents, rule.Between(0, 100_000_000_00)),
	)
}

func StoreUpkeep(r *web.Request) *web.Response {
	upkeep, err := models.Mine[models.Upkeep](r).FromRoute(r, "upkeep")
	if err != nil {
		return web.Fail(err)
	}
	outcome, failed := outcomeFrom(r)
	if failed != nil {
		return failed
	}
	entry, err := actions.CompleteUpkeep(r, &upkeep, outcome)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "undo", fmt.Sprintf("/entries/%d", entry.ID))
	inertia.Flash(r, "toast", "Done. Next due "+upkeep.DueOn.Format("January 2, 2006"))

	return web.Back()
}

func StoreJob(r *web.Request) *web.Response {
	job, err := models.Mine[models.Job](r).WhereNe("stage", models.StageDone).FromRoute(r, "job")
	if err != nil {
		return web.Fail(err)
	}
	outcome, failed := outcomeFrom(r)
	if failed != nil {
		return failed
	}
	if err := actions.FinishJob(r, &job, outcome); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Done. It's in the timeline")

	return web.Back()
}

// UpdateUpkeep puts an upkeep off: until next week, or until its next time round.
func UpdateUpkeep(r *web.Request) *web.Response {
	upkeep, err := models.Mine[models.Upkeep](r).FromRoute(r, "upkeep")
	if err != nil {
		return web.Fail(err)
	}

	today := models.Today(r)
	upkeep.DueOn = today.AddDays(7)
	if r.PathValue("until") == "next-time" {
		upkeep.DueOn = upkeep.NextAfter(today)
	}
	if err := model.Save(r, &upkeep); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Moved to "+upkeep.DueOn.Format("January 2, 2006"))

	return web.Back()
}

func outcomeFrom(r *web.Request) (actions.Outcome, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return actions.Outcome{}, web.Fail(err)
	}
	if field, err := (models.Links{PersonID: form.PersonID}).Check(r); err != nil {
		return actions.Outcome{}, web.Fail(err)
	} else if field != "" {
		return actions.Outcome{}, web.Invalid(field, "Pick someone from this house's people.")
	}

	on := models.Today(r)
	if form.On != nil {
		if form.On.After(on) {
			return actions.Outcome{}, web.Invalid("on", "That day hasn't happened yet.")
		}
		on = *form.On
	}

	return actions.Outcome{On: on, Body: form.Body, CostCents: form.CostCents, PersonID: form.PersonID}, nil
}
