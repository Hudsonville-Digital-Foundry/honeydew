// Package entries is the timeline: everything that has happened to the house.
package entries

import (
	"context"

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
	HappenedOn date.Date `json:"happened_on"`
	Title      string    `json:"title"`
	Body       *string   `json:"body"`
	CostCents  *int64    `json:"cost_cents"`
	ThingID    *int64    `json:"thing_id"`
	PlaceID    *int64    `json:"place_id"`
	JobID      *int64    `json:"job_id"`
	PersonID   *int64    `json:"person_id"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HappenedOn, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(150)),
		rule.Field(&f.Body, rule.Max(20000)),
		rule.Field(&f.CostCents, rule.Between(0, 100_000_000_00)),
	)
}

func (f *Form) Fill(entry *models.Entry) {
	entry.HappenedOn, entry.Title, entry.Body, entry.CostCents = f.HappenedOn, f.Title, f.Body, f.CostCents
	entry.ThingID, entry.PlaceID, entry.JobID, entry.PersonID = f.ThingID, f.PlaceID, f.JobID, f.PersonID
}

func Index(r *web.Request) *web.Response {
	entries, err := models.Mine[models.Entry](r).With("thing", "place", "person", "papers").
		OrderByDesc("happened_on").OrderByDesc("id").Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Timeline", inertia.Props{"entries": entries})
}

func Store(r *web.Request) *web.Response {
	form, failed := validate(r)
	if failed != nil {
		return failed
	}

	entry := New(r, &form)
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Added to the timeline")

	return web.Back()
}

// New is an entry from a filled-in form, recorded by the current member.
func New(ctx context.Context, form *Form) models.Entry {
	entry := models.Entry{HouseID: models.CurrentHouse(ctx).ID, Kind: models.EntryNote, RecordedBy: &models.CurrentUser(ctx).Name}
	if form.JobID != nil {
		entry.Kind = models.EntryCost
	}
	form.Fill(&entry)

	return entry
}

func Update(r *web.Request) *web.Response {
	entry, err := models.Mine[models.Entry](r).FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	form, failed := validate(r)
	if failed != nil {
		return failed
	}

	form.Fill(&entry)
	if err := model.Save(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	entry, err := models.Mine[models.Entry](r).FromRoute(r, "entry")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteEntry(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func validate(r *web.Request) (Form, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return Form{}, web.Fail(err)
	}
	if form.HappenedOn.After(models.Today(r)) {
		return Form{}, web.Invalid("happened_on", "That day hasn't happened yet.")
	}
	links := models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID, JobID: form.JobID, PersonID: form.PersonID}
	if field, err := links.Check(r); err != nil {
		return Form{}, web.Fail(err)
	} else if field != "" {
		return Form{}, web.Invalid(field, "Pick something in this house.")
	}

	return form, nil
}
