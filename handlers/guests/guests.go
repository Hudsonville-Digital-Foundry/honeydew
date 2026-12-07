// Package guests shares part of the house through a link, with no account: a tenant, a house
// sitter, a buyer.
package guests

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/handlers/papers"
	"honeydew/models"
	"honeydew/notify"
)

type Form struct {
	Name       string     `json:"name"`
	Welcome    *string    `json:"welcome"`
	PlaceIDs   []int64    `json:"place_ids"`
	PersonIDs  []int64    `json:"person_ids"`
	WholeHouse bool       `json:"whole_house"`
	History    bool       `json:"history"`
	CanReport  bool       `json:"can_report"`
	ExpiresOn  *date.Date `json:"expires_on"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Welcome, rule.Max(10000)),
		rule.Field(&f.PlaceIDs, rule.Max(200)),
		rule.Field(&f.PersonIDs, rule.Max(200)),
	)
}

func (f *Form) fill(guest *models.Guest) {
	guest.Name, guest.Welcome = f.Name, f.Welcome
	guest.PlaceIDs, guest.PersonIDs = db.NewJSON(append([]int64{}, f.PlaceIDs...)), db.NewJSON(append([]int64{}, f.PersonIDs...))
	guest.WholeHouse, guest.History, guest.CanReport, guest.ExpiresOn = f.WholeHouse, f.History, f.CanReport, f.ExpiresOn
}

type listed struct {
	models.Guest
	URL string `json:"url"`
}

func Index(r *web.Request) *web.Response {
	guests, err := models.Mine[models.Guest](r).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	list := []listed{}
	for _, guest := range guests {
		list = append(list, listed{guest, urls.To(r, "/guest/"+guest.Token)})
	}

	return inertia.Render("Guests", inertia.Props{"guests": list})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	guest := models.Guest{HouseID: models.CurrentHouse(r).ID, Token: str.Random(40)}
	form.fill(&guest)
	if err := model.Create(r, &guest); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	guest, err := models.Mine[models.Guest](r).FromRoute(r, "guest")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.fill(&guest)
	if err := model.Save(r, &guest); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	guest, err := models.Mine[models.Guest](r).FromRoute(r, "guest")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &guest); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// What a guest gets to see. These are spelled out field by field, so a new column on a record
// never reaches guests by accident.
type (
	seenRoom struct {
		Name   string        `json:"name"`
		Facts  []models.Fact `json:"facts"`
		Things []seenThing   `json:"things"`
		Papers []seenPaper   `json:"papers"`
	}
	seenThing struct {
		Name   string        `json:"name"`
		Facts  []models.Fact `json:"facts"`
		Papers []seenPaper   `json:"papers"`
	}
	seenPaper struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	seenPerson struct {
		Name  string  `json:"name"`
		Trade *string `json:"trade"`
		Phone *string `json:"phone"`
	}
	seenEntry struct {
		On    date.Date `json:"on"`
		Title string    `json:"title"`
	}
)

// Show is the guest's page.
func Show(r *web.Request) *web.Response {
	guest, ctx, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, guest, db.Values{"seen_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	places, err := models.Places(ctx)
	if err != nil {
		return web.Fail(err)
	}
	things, err := models.Mine[models.Thing](ctx).WhereNull("retired_on").OrderBy("name").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	manuals, err := models.Mine[models.Paper](ctx).WhereEq("kind", "manual").OrderBy("name").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}
	people, err := models.Mine[models.Person](ctx).WhereIn("id", guest.PersonIDs.V).OrderBy("name").Get(ctx)
	if err != nil {
		return web.Fail(err)
	}

	rooms := []seenRoom{}
	for _, place := range places {
		if guest.Sees(&place.ID) {
			room := seenRoom{Name: place.Name, Facts: filled(place.Facts.V), Things: inside(things, manuals, &place.ID), Papers: []seenPaper{}}
			for _, manual := range manuals {
				if manual.ThingID == nil && manual.PlaceID != nil && *manual.PlaceID == place.ID {
					room.Papers = append(room.Papers, seenPaper{manual.ID, manual.Name})
				}
			}
			rooms = append(rooms, room)
		}
	}
	if guest.WholeHouse {
		rooms = append(rooms, seenRoom{Name: "Whole house", Facts: []models.Fact{}, Things: inside(things, manuals, nil), Papers: []seenPaper{}})
	}

	called := []seenPerson{}
	for _, person := range people {
		called = append(called, seenPerson{person.Name, person.Trade, person.Phone})
	}

	history := []seenEntry{}
	if guest.History {
		entries, err := models.Mine[models.Entry](ctx).With("thing").OrderByDesc("happened_on").OrderByDesc("id").Get(ctx)
		if err != nil {
			return web.Fail(err)
		}
		for _, entry := range entries {
			at := entry.PlaceID
			if at == nil && entry.Thing != nil {
				at = entry.Thing.PlaceID
			}
			if guest.Sees(at) {
				history = append(history, seenEntry{entry.HappenedOn, entry.Title})
			}
		}
	}

	return inertia.Render("Guest", inertia.Props{
		"token": guest.Token, "house_name": models.CurrentHouse(ctx).Name, "welcome": guest.Welcome,
		"rooms": rooms, "people": called, "history": history, "can_report": guest.CanReport,
	}).WithHeader("X-Robots-Tag", "noindex").WithHeader("Referrer-Policy", "no-referrer")
}

// ShowPaper serves a manual for something the guest can see.
func ShowPaper(r *web.Request) *web.Response {
	guest, ctx, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	paper, err := models.Mine[models.Paper](ctx).With("thing").WhereEq("kind", "manual").FromRoute(r, "paper")
	if err != nil {
		return web.Fail(err)
	}

	at, known := paper.PlaceID, paper.PlaceID != nil
	if paper.Thing != nil {
		at, known = paper.Thing.PlaceID, paper.Thing.RetiredOn == nil
	}
	if !known || !guest.Sees(at) {
		return web.Fail(&db.NotFoundError{})
	}

	return papers.Serve(&paper)
}

type Report struct {
	Problem string  `json:"problem"`
	Details *string `json:"details"`
}

func (f *Report) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Problem, rule.Required, rule.Max(150)),
		rule.Field(&f.Details, rule.Max(2000)),
	)
}

// StoreReport turns a guest's problem into a job, and tells the household.
func StoreReport(r *web.Request) *web.Response {
	guest, _, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if !guest.CanReport {
		return web.Fail(&db.NotFoundError{})
	}
	form, err := r.Validate[Report]()
	if err != nil {
		return web.Fail(err)
	}

	notes := "Reported by " + guest.Name + "."
	if form.Details != nil {
		notes += "\n\n" + *form.Details
	}
	job := models.Job{HouseID: guest.HouseID, Name: form.Problem, Notes: &notes, Stage: models.StageTodo, Tags: db.NewJSON([]string{"reported"})}
	if err := model.Create(r, &job); err != nil {
		return web.Fail(err)
	}
	// The job is saved either way, so a phone that can't be reached isn't the guest's problem...
	if err := notify.Everyone(r, notify.Message{Title: guest.Name + " reported a problem", Body: form.Problem, Path: "/todo"}); err != nil {
		r.Report(err)
	}
	inertia.Flash(r, "reported", true)

	return web.Back()
}

func find(r *web.Request) (*models.Guest, context.Context, error) {
	guest, err := model.Query[models.Guest]().WhereEq("token", r.PathValue("token")).First(r)
	if err != nil {
		return nil, nil, err
	}
	house, err := model.Find[models.House](r, guest.HouseID)
	if err != nil {
		return nil, nil, err
	}
	if guest.ExpiresOn != nil && guest.ExpiresOn.Before(house.Today(r)) {
		return nil, nil, &db.NotFoundError{}
	}

	return &guest, models.WithHouse(r.Context(), &house), nil
}

func inside(things []models.Thing, manuals []models.Paper, placeID *int64) []seenThing {
	found := []seenThing{}
	for _, thing := range things {
		if !same(thing.PlaceID, placeID) {
			continue
		}
		seen := seenThing{Name: thing.Name, Facts: filled(thing.Facts.V), Papers: []seenPaper{}}
		for _, manual := range manuals {
			if manual.ThingID != nil && *manual.ThingID == thing.ID {
				seen.Papers = append(seen.Papers, seenPaper{manual.ID, manual.Name})
			}
		}
		// A bare name tells a guest nothing...
		if len(seen.Facts)+len(seen.Papers) > 0 {
			found = append(found, seen)
		}
	}

	return found
}

func same(a, b *int64) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func filled(facts []models.Fact) []models.Fact {
	return slices.DeleteFunc(slices.Clone(facts), func(fact models.Fact) bool { return strings.TrimSpace(fact.Value) == "" })
}
