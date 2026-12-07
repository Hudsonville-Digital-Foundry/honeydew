package upkeep

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name      string    `json:"name"`
	How       *string   `json:"how"`
	ThingID   *int64    `json:"thing_id"`
	PlaceID   *int64    `json:"place_id"`
	Every     int64     `json:"every"`
	Unit      string    `json:"unit"`
	Month     *int64    `json:"month"`
	FromMonth *int64    `json:"from_month"`
	ToMonth   *int64    `json:"to_month"`
	DueOn     date.Date `json:"due_on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.How, rule.Max(5000)),
		rule.Field(&f.Every, rule.Required, rule.Between(1, 365)),
		rule.Field(&f.Unit, rule.Required, rule.In(models.Units...)),
		rule.Field(&f.Month, rule.Between(1, 12)),
		rule.Field(&f.FromMonth, rule.Between(1, 12)),
		rule.Field(&f.ToMonth, rule.Between(1, 12)),
		rule.Field(&f.DueOn, rule.Required),
	)
}

func (f *Form) Fill(upkeep *models.Upkeep) {
	upkeep.Name, upkeep.How = f.Name, f.How
	upkeep.ThingID, upkeep.PlaceID = f.ThingID, f.PlaceID
	upkeep.Every, upkeep.Unit, upkeep.Month, upkeep.DueOn = f.Every, f.Unit, f.Month, f.DueOn
	// Half a season is no season...
	upkeep.FromMonth, upkeep.ToMonth = nil, nil
	if f.FromMonth != nil && f.ToMonth != nil {
		upkeep.FromMonth, upkeep.ToMonth = f.FromMonth, f.ToMonth
	}
	if upkeep.Month != nil {
		upkeep.Unit, upkeep.FromMonth, upkeep.ToMonth = "years", nil, nil
	}
}

func Store(r *web.Request) *web.Response {
	upkeep := models.Upkeep{HouseID: models.CurrentHouse(r).ID}

	return save(r, &upkeep, func() error { return model.Create(r, &upkeep) })
}

func Update(r *web.Request) *web.Response {
	upkeep, err := models.Mine[models.Upkeep](r).FromRoute(r, "upkeep")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, &upkeep, func() error { return model.Save(r, &upkeep) })
}

func Destroy(r *web.Request) *web.Response {
	upkeep, err := models.Mine[models.Upkeep](r).FromRoute(r, "upkeep")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &upkeep); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func save(r *web.Request, upkeep *models.Upkeep, write func() error) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	links := models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID}
	if field, err := links.Check(r); err != nil {
		return web.Fail(err)
	} else if field != "" {
		return web.Invalid(field, "Pick something in this house.")
	}

	form.Fill(upkeep)
	if err := write(); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
