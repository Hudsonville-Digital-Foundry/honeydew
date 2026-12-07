package things

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name          string        `json:"name"`
	PlaceID       *int64        `json:"place_id"`
	Maker         *string       `json:"maker"`
	Model         *string       `json:"model"`
	Serial        *string       `json:"serial"`
	InstalledOn   *date.Date    `json:"installed_on"`
	WarrantyUntil *date.Date    `json:"warranty_until"`
	RetiredOn     *date.Date    `json:"retired_on"`
	Facts         []models.Fact `json:"facts"`
	Notes         *string       `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Maker, rule.Max(100)),
		rule.Field(&f.Model, rule.Max(100)),
		rule.Field(&f.Serial, rule.Max(100)),
		rule.Field(&f.Facts, rule.Max(50)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func (f *Form) fill(thing *models.Thing) {
	thing.Name, thing.PlaceID = f.Name, f.PlaceID
	thing.Maker, thing.Model, thing.Serial = f.Maker, f.Model, f.Serial
	thing.InstalledOn, thing.WarrantyUntil, thing.RetiredOn = f.InstalledOn, f.WarrantyUntil, f.RetiredOn
	thing.Facts.V = models.CleanFacts(f.Facts)
	thing.Notes = f.Notes
}

func Index(r *web.Request) *web.Response {
	things, err := models.Mine[models.Thing](r).With("place").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Things/Index", inertia.Props{"things": things})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, err := (models.Links{PlaceID: form.PlaceID}).Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick a room in this house.")
	}

	thing := models.Thing{HouseID: models.CurrentHouse(r).ID}
	form.fill(&thing)
	if err := model.Create(r, &thing); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("things.show", "thing", thing.ID)
}

func Show(r *web.Request) *web.Response {
	thing, err := models.Mine[models.Thing](r).With("place").FromRoute(r, "thing")
	if err != nil {
		return web.Fail(err)
	}
	upkeep, err := models.Mine[models.Upkeep](r).WhereEq("thing_id", thing.ID).OrderBy("due_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := models.Mine[models.Job](r).WhereEq("thing_id", thing.ID).WhereNe("stage", models.StageDone).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := models.Mine[models.Entry](r).With("person", "papers").WhereEq("thing_id", thing.ID).
		OrderByDesc("happened_on").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	papers, err := models.Mine[models.Paper](r).WhereEq("thing_id", thing.ID).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Things/Show", inertia.Props{
		"thing": thing, "upkeep": upkeep, "jobs": jobs, "entries": entries, "papers": papers,
	})
}

func Update(r *web.Request) *web.Response {
	thing, err := models.Mine[models.Thing](r).FromRoute(r, "thing")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if field, err := (models.Links{PlaceID: form.PlaceID}).Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick a room in this house.")
	}

	form.fill(&thing)
	if err := model.Save(r, &thing); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy removes the thing and its upkeep. Its history stays in the timeline.
func Destroy(r *web.Request) *web.Response {
	thing, err := models.Mine[models.Thing](r).FromRoute(r, "thing")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &thing); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("things.index")
}
