package places

import (
	"context"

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
		rule.Field(&f.Facts, rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func (f *Form) Fill(place *models.Place) {
	place.Name, place.Floor, place.Notes = f.Name, f.Floor, f.Notes
	place.Facts.V = models.CleanFacts(f.Facts)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	place := models.Place{HouseID: models.CurrentHouse(r).ID}
	form.Fill(&place)
	if place.Position, err = Last(r); err != nil {
		return web.Fail(err)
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
	contents, err := Contents(r, &place)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Places/Show", contents)
}

// Contents is the place with everything about it.
func Contents(ctx context.Context, place *models.Place) (inertia.Props, error) {
	things, err := models.Mine[models.Thing](ctx).WhereEq("place_id", place.ID).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	upkeep, err := models.Mine[models.Upkeep](ctx).With("thing").
		Scope(at[models.Upkeep](place.ID)).OrderBy("due_on").Get(ctx)
	if err != nil {
		return nil, err
	}
	jobs, err := models.Mine[models.Job](ctx).With("thing").WhereNe("stage", models.StageDone).
		Scope(at[models.Job](place.ID)).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := models.Mine[models.Entry](ctx).With("thing", "person", "papers").
		Scope(at[models.Entry](place.ID)).OrderByDesc("happened_on").OrderByDesc("id").Limit(50).Get(ctx)
	if err != nil {
		return nil, err
	}
	papers, err := models.Mine[models.Paper](ctx).WhereEq("place_id", place.ID).Latest("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	plans, err := models.Mine[models.Plan](ctx).WhereEq("place_id", place.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"plans": plans,
		"place": place, "things": things, "upkeep": upkeep, "jobs": jobs, "entries": entries, "papers": papers,
	}, nil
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

	form.Fill(&place)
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

// Last is the position after the house's last place.
func Last(ctx context.Context) (int64, error) {
	last, err := models.Mine[models.Place](ctx).Max[*int64](ctx, "position")
	if err != nil || last == nil {
		return 0, err
	}

	return *last + 1, nil
}
