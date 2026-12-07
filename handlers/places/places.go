package places

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name  string        `json:"name"`
	Floor string        `json:"floor"`
	Facts []models.Fact `json:"facts"`
	Notes *string       `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Floor, rule.Required, rule.In(models.Floors...)),
		rule.Field(&f.Facts, rule.Max(50)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	last, err := models.Mine[models.Place](r).Max[*int64](r, "position")
	if err != nil {
		return web.Fail(err)
	}
	place := models.Place{
		HouseID: models.CurrentHouse(r).ID, Name: form.Name, Floor: form.Floor, Notes: form.Notes,
		Facts: db.JSON[[]models.Fact]{V: models.CleanFacts(form.Facts)},
	}
	if last != nil {
		place.Position = *last + 1
	}
	if err := model.Create(r, &place); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("places.show", "place", place.ID)
}

func Show(r *web.Request) *web.Response {
	place, err := models.Mine[models.Place](r).FromRoute(r, "place")
	if err != nil {
		return web.Fail(err)
	}
	things, err := models.Mine[models.Thing](r).WhereEq("place_id", place.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	upkeep, err := models.Mine[models.Upkeep](r).With("thing").
		Scope(at[models.Upkeep](place.ID)).OrderBy("due_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := models.Mine[models.Job](r).With("thing").WhereNe("stage", models.StageDone).
		Scope(at[models.Job](place.ID)).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := models.Mine[models.Entry](r).With("thing", "person", "papers").
		Scope(at[models.Entry](place.ID)).OrderByDesc("happened_on").OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	papers, err := models.Mine[models.Paper](r).WhereEq("place_id", place.ID).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Places/Show", inertia.Props{
		"place": place, "things": things, "upkeep": upkeep, "jobs": jobs, "entries": entries, "papers": papers,
	})
}

func Update(r *web.Request) *web.Response {
	place, err := models.Mine[models.Place](r).FromRoute(r, "place")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	place.Name, place.Floor, place.Notes = form.Name, form.Floor, form.Notes
	place.Facts.V = models.CleanFacts(form.Facts)
	if err := model.Save(r, &place); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy removes the room. What was in it stays in the house without a room.
func Destroy(r *web.Request) *web.Response {
	place, err := models.Mine[models.Place](r).FromRoute(r, "place")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &place); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

// at keeps what's about the place, or about something in it.
func at[T any](placeID int64) func(*model.Builder[T]) *model.Builder[T] {
	things := model.Query[models.Thing]().WhereEq("place_id", placeID).Select("id")

	return func(q *model.Builder[T]) *model.Builder[T] {
		return q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			return q.WhereEq("place_id", placeID).OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
				return q.WhereIn("thing_id", things)
			})
		})
	}
}
