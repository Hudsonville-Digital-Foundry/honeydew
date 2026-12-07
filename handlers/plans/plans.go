// Package plans draws rooms to scale.
package plans

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/actions"
	"honeydew/models"
)

// NewPlan starts from a room's inside measurements, in feet.
type NewPlan struct {
	Name    string  `json:"name"`
	PlaceID *int64  `json:"place_id"`
	JobID   *int64  `json:"job_id"`
	Width   float64 `json:"width"`
	Length  float64 `json:"length"`
}

func (f *NewPlan) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Width, rule.Required, rule.Between(1, 500)),
		rule.Field(&f.Length, rule.Required, rule.Between(1, 500)),
	)
}

type Drawing struct {
	Name          string            `json:"name"`
	PlaceID       *int64            `json:"place_id"`
	JobID         *int64            `json:"job_id"`
	Items         []models.PlanItem `json:"items"`
	BackdropID    *int64            `json:"backdrop_id"`
	BackdropWidth float64           `json:"backdrop_width"`
	Version       int64             `json:"version"`
}

func (f *Drawing) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.BackdropWidth, rule.Between(0, 12000)),
	)
}

func Index(r *web.Request) *web.Response {
	plans, err := models.Mine[models.Plan](r).With("place", "job").OrderByDesc("updated_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plans/Index", inertia.Props{"plans": plans})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPlan]()
	if err != nil {
		return web.Fail(err)
	}
	if field, err := (models.Links{PlaceID: form.PlaceID, JobID: form.JobID}).Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick something in this house.")
	}

	plan := models.Plan{HouseID: models.CurrentHouse(r).ID, Name: form.Name, PlaceID: form.PlaceID, JobID: form.JobID}
	plan.Items.V = models.RectangleRoom(form.Width*12, form.Length*12)
	if err := model.Create(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("plans.show", "plan", plan.ID)
}

func Show(r *web.Request) *web.Response {
	plan, err := models.Mine[models.Plan](r).FromRoute(r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	pictures, err := models.Mine[models.Paper](r).WhereIn("mime", []string{"image/jpeg", "image/png", "image/webp"}).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Plans/Show", inertia.Props{"plan": plan, "pictures": pictures})
}

func Update(r *web.Request) *web.Response {
	plan, err := models.Mine[models.Plan](r).FromRoute(r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Drawing]()
	if err != nil {
		return web.Fail(err)
	}
	if field, err := (models.Links{PlaceID: form.PlaceID, JobID: form.JobID, PaperID: form.BackdropID}).Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick something in this house.")
	}

	plan.Name, plan.PlaceID, plan.JobID = form.Name, form.PlaceID, form.JobID
	plan.BackdropID, plan.BackdropWidth, plan.Items.V = form.BackdropID, form.BackdropWidth, form.Items
	problem, err := actions.SavePlan(r, &plan, form.Version)
	if err != nil {
		return web.Fail(err)
	}
	if problem != "" {
		return web.Invalid("items", problem)
	}

	// The drawing board saves in the background as you draw...
	return web.JSON(map[string]any{"version": plan.Version})
}

func Destroy(r *web.Request) *web.Response {
	plan, err := models.Mine[models.Plan](r).FromRoute(r, "plan")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &plan); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("plans.index")
}
