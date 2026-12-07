package people

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type Form struct {
	Name    string  `json:"name"`
	Trade   *string `json:"trade"`
	Company *string `json:"company"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Notes   *string `json:"notes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Trade, rule.Max(100)),
		rule.Field(&f.Company, rule.Max(100)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(10000)),
	)
}

func (f *Form) Fill(person *models.Person) {
	person.Name, person.Trade, person.Company = f.Name, f.Trade, f.Company
	person.Phone, person.Email, person.Notes = f.Phone, f.Email, f.Notes
}

func Index(r *web.Request) *web.Response {
	people, err := models.Mine[models.Person](r).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Index", inertia.Props{"people": people})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	person := models.Person{HouseID: models.CurrentHouse(r).ID}
	form.Fill(&person)
	if err := model.Create(r, &person); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("people.show", "person", person.ID)
}

func Show(r *web.Request) *web.Response {
	person, err := models.Mine[models.Person](r).FromRoute(r, "person")
	if err != nil {
		return web.Fail(err)
	}
	entries, err := models.Mine[models.Entry](r).With("thing", "place", "papers").WhereEq("person_id", person.ID).
		OrderByDesc("happened_on").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	papers, err := models.Mine[models.Paper](r).WhereEq("person_id", person.ID).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("People/Show", inertia.Props{"person": person, "entries": entries, "papers": papers})
}

func Update(r *web.Request) *web.Response {
	person, err := models.Mine[models.Person](r).FromRoute(r, "person")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&person)
	if err := model.Save(r, &person); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	person, err := models.Mine[models.Person](r).FromRoute(r, "person")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &person); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("people.index")
}
