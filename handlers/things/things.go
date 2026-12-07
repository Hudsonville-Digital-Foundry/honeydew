package things

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
	"honeydew/starter"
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
		rule.Field(&f.Facts, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func (f *Form) Fill(thing *models.Thing) {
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
	form.Fill(&thing)
	if err := model.Create(r, &thing); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("things.show", "thing", thing.ID)
}

// FromCatalog is something picked from the catalog, and what to call it here.
type FromCatalog struct {
	Pick    string  `json:"pick"`
	Name    *string `json:"name"`
	PlaceID *int64  `json:"place_id"`
}

func (f *FromCatalog) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Pick, rule.Required), rule.Field(&f.Name, rule.Max(60)))
}

// StorePicked adds something from the catalog, with its upkeep.
func StorePicked(r *web.Request) *web.Response {
	form, err := r.Validate[FromCatalog]()
	if err != nil {
		return web.Fail(err)
	}
	if field, err := (models.Links{PlaceID: form.PlaceID}).Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick a room in this house.")
	}

	name := ""
	if form.Name != nil {
		name = *form.Name
	}
	thing, err := starter.Add(r, form.Pick, name, form.PlaceID)
	if err != nil {
		return web.Fail(err)
	}
	if thing == nil {
		return web.Invalid("pick", "Pick something from the list.")
	}

	return web.RedirectRoute("things.show", "thing", thing.ID)
}

// Labels is a page of things to print as labels, with a code that opens each one.
func Labels(r *web.Request) *web.Response {
	things, err := models.Mine[models.Thing](r).With("place").WhereNull("retired_on").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Things/Labels", inertia.Props{"things": things, "address": urls.To(r, "/things/")})
}

func Show(r *web.Request) *web.Response {
	thing, err := models.Mine[models.Thing](r).With("place").FromRoute(r, "thing")
	if err != nil {
		return web.Fail(err)
	}
	contents, err := Contents(r, &thing)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Things/Show", contents)
}

// Contents is the thing with everything about it.
func Contents(ctx context.Context, thing *models.Thing) (inertia.Props, error) {
	upkeep, err := models.Mine[models.Upkeep](ctx).WhereEq("thing_id", thing.ID).OrderBy("due_on").Get(ctx)
	if err != nil {
		return nil, err
	}
	jobs, err := models.Mine[models.Job](ctx).WhereEq("thing_id", thing.ID).WhereNe("stage", models.StageDone).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := models.Mine[models.Entry](ctx).With("person", "papers").WhereEq("thing_id", thing.ID).
		OrderByDesc("happened_on").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	papers, err := models.Mine[models.Paper](ctx).WhereEq("thing_id", thing.ID).Latest("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"thing": thing, "upkeep": upkeep, "jobs": jobs, "entries": entries, "papers": papers,
	}, nil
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

	form.Fill(&thing)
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
