package jobs

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name        string     `json:"name"`
	Notes       *string    `json:"notes"`
	Stage       string     `json:"stage"`
	WaitingOn   *string    `json:"waiting_on"`
	DueOn       *date.Date `json:"due_on"`
	BudgetCents *int64     `json:"budget_cents"`
	ThingID     *int64     `json:"thing_id"`
	PlaceID     *int64     `json:"place_id"`
	PersonID    *int64     `json:"person_id"`
	UserID      *int64     `json:"user_id"`
	Tags        []string   `json:"tags"`
}

// Rules leaves done out of the stages: finishing a job goes through completions, so it always
// reaches the timeline.
func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Notes, rule.Max(20000)),
		rule.Field(&f.Stage, rule.Required, rule.In(models.StageTodo, models.StageWaiting, models.StageDoing)),
		rule.Field(&f.WaitingOn, rule.Max(150)),
		rule.Field(&f.BudgetCents, rule.Between(0, 100_000_000_00)),
		rule.Field(&f.Tags, rule.Max(20), rule.Each(rule.Max(40))),
		rule.Field(&f.UserID, model.Exists[models.User]()),
	)
}

func (f *Form) Fill(job *models.Job) {
	job.Name, job.Notes, job.Stage, job.WaitingOn = f.Name, f.Notes, f.Stage, f.WaitingOn
	job.DueOn, job.BudgetCents = f.DueOn, f.BudgetCents
	job.ThingID, job.PlaceID, job.PersonID, job.UserID = f.ThingID, f.PlaceID, f.PersonID, f.UserID
	job.Tags.V = models.CleanTags(f.Tags)
	job.FinishedOn = nil
	if job.Stage != models.StageWaiting {
		job.WaitingOn = nil
	}
}

func Store(r *web.Request) *web.Response {
	form, failed := validate(r)
	if failed != nil {
		return failed
	}

	job := models.Job{HouseID: models.CurrentHouse(r).ID}
	form.Fill(&job)
	if err := model.Create(r, &job); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("jobs.show", "job", job.ID)
}

func Show(r *web.Request) *web.Response {
	job, err := models.Mine[models.Job](r).With("thing", "place", "person", "user", "steps").FromRoute(r, "job")
	if err != nil {
		return web.Fail(err)
	}
	contents, err := Contents(r, &job)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Jobs/Show", contents)
}

// Contents is the job with everything about it.
func Contents(ctx context.Context, job *models.Job) (inertia.Props, error) {
	entries, err := models.Mine[models.Entry](ctx).With("person", "papers").WhereEq("job_id", job.ID).
		OrderByDesc("happened_on").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	papers, err := models.Mine[models.Paper](ctx).WhereEq("job_id", job.ID).Latest("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	plans, err := models.Mine[models.Plan](ctx).WhereEq("job_id", job.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"plans": plans, "job": job, "entries": entries, "papers": papers,
	}, nil
}

// Update also reopens a finished job, by moving it back to an open stage.
func Update(r *web.Request) *web.Response {
	job, err := models.Mine[models.Job](r).FromRoute(r, "job")
	if err != nil {
		return web.Fail(err)
	}
	form, failed := validate(r)
	if failed != nil {
		return failed
	}

	form.Fill(&job)
	if err := model.Save(r, &job); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	job, err := models.Mine[models.Job](r).FromRoute(r, "job")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &job); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("todo")
}

func validate(r *web.Request) (Form, *web.Response) {
	form, err := r.Validate[Form]()
	if err != nil {
		return Form{}, web.Fail(err)
	}
	links := models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID, PersonID: form.PersonID}
	if field, err := links.Check(r); err != nil {
		return Form{}, web.Fail(err)
	} else if field != "" {
		return Form{}, web.Invalid(field, "Pick something in this house.")
	}

	return form, nil
}
