package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"honeydew/models"
	"honeydew/tests"
)

func TestAGuestSeesOnlyWhatsShared(t *testing.T) {
	c := tests.New(t)
	c.TravelTo(time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC))
	owner, house := tests.Household(t, c)
	ctx := tests.In(c, house)
	ids := map[string]int64{}
	for _, name := range []string{"Kitchen", "Office"} {
		place := models.Place{HouseID: house.ID, Name: name, Floor: "main"}
		place.Facts.V = []models.Fact{{Label: "Paint", Value: name + " paint"}}
		tests.Must(t, model.Create(ctx, &place))
		thing := models.Thing{HouseID: house.ID, PlaceID: &place.ID, Name: name + " thing", Serial: new("SERIAL-" + name), Notes: new("SECRET note")}
		thing.Facts.V = []models.Fact{{Label: "Bulb", Value: "A19"}, {Label: "Blank"}}
		tests.Must(t, model.Create(ctx, &thing))
		ids[name] = place.ID
		for _, kind := range []string{"manual", "receipt"} {
			c.ActingAs(owner).Upload("/papers", url.Values{"kind": {kind}, "thing_id": {fmt.Sprint(thing.ID)}},
				webtest.File{Field: "files[]", Name: name + "-" + kind + ".pdf", Content: []byte("%PDF-1.4\n")})
		}
		tests.Must(t, model.Create(ctx, &models.Entry{
			HouseID: house.ID, Kind: "note", Title: name + " repair", HappenedOn: tests.Date(t, "2026-01-02"), ThingID: &thing.ID,
			CostCents: new(int64(98765)), Body: new("SECRET body"), RecordedBy: &owner.Name,
		}))
	}

	c.ActingAs(owner).PostJSON("/guests", map[string]any{
		"name": "Tess the tenant", "welcome": "Hi", "place_ids": []int64{ids["Kitchen"]}, "history": true, "can_report": true, "expires_on": "2026-12-31",
	})
	guest, err := model.Query[models.Guest]().First(ctx)
	tests.Must(t, err)
	path := "/guest/" + guest.Token

	visitor := c.NewBrowser()
	page := visitor.Get(path).AssertOK().Body
	for _, want := range []string{"Kitchen thing", "Kitchen paint", "Kitchen-manual", "Kitchen repair", "A19"} {
		if !strings.Contains(page, want) {
			t.Errorf("the guest can't see %q", want)
		}
	}
	for _, secret := range []string{"Office", "SERIAL", "SECRET", "98765", "receipt", "Olive", "Blank"} {
		if strings.Contains(page, secret) {
			t.Errorf("the guest can see %q", secret)
		}
	}

	papers, err := model.Query[models.Paper]().OrderBy("id").Get(ctx)
	tests.Must(t, err)
	for _, paper := range papers {
		response := visitor.Get(fmt.Sprintf("%s/papers/%d", path, paper.ID))
		if paper.Name == "Kitchen-manual" {
			response.AssertOK()
		} else {
			response.AssertNotFound()
		}
	}

	visitor.PostJSON(path+"/report", map[string]any{"problem": "The tap drips"})
	job, err := model.Query[models.Job]().First(ctx)
	tests.Must(t, err)
	if job.Name != "The tap drips" || !strings.Contains(*job.Notes, "Tess the tenant") || job.Tags.V[0] != "reported" {
		t.Errorf("the report became %+v", job)
	}

	tests.Must(t, model.Update(ctx, &guest, db.Values{"can_report": false}))
	visitor.PostJSON(path+"/report", map[string]any{"problem": "Again"}).AssertNotFound()
	c.TravelTo(time.Date(2027, 1, 2, 17, 0, 0, 0, time.UTC))
	visitor.Get(path).AssertNotFound()
	visitor.Get(fmt.Sprintf("%s/papers/%d", path, papers[0].ID)).AssertNotFound()
}

func TestTheStatusFeedCountsTheLights(t *testing.T) {
	c := tests.New(t)
	_, house := tests.Household(t, c)
	place := models.Place{HouseID: house.ID, Name: "Kitchen", Floor: "main"}
	place.Facts.V = []models.Fact{}
	tests.Must(t, model.Create(c.Context(), &place))
	tests.Must(t, model.Create(c.Context(), &models.Upkeep{HouseID: house.ID, PlaceID: &place.ID, Name: "Wipe", Every: 1, Unit: "days", DueOn: tests.Date(t, "2020-01-01")}))

	c.NewBrowser().GetJSON("/calendar/"+house.CalendarToken+"/status.json").AssertOK().
		AssertJSONPath("lights", 1).AssertJSONPath("needs", []string{"Wipe"})
	c.NewBrowser().GetJSON("/calendar/nonsense/status.json").AssertNotFound()
}

func TestAPlanKeepsTwoPeopleFromErasingEachOther(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	c.ActingAs(owner).PostJSON("/plans", map[string]any{"name": "Attic nook", "width": 10, "length": 8.5})
	plan, err := model.Query[models.Plan]().First(c.Context())
	tests.Must(t, err)
	if len(plan.Items.V) != 4 || plan.Items.V[1].Y2 != 102 {
		t.Fatalf("started with %+v", plan.Items.V)
	}
	path := fmt.Sprintf("/plans/%d", plan.ID)
	bench := map[string]any{"id": "bench", "kind": "box", "x": 30, "y": 12, "w": 60, "h": 20, "label": "Bench"}

	c.ActingAs(owner).PutJSON(path, map[string]any{"name": "Nook", "items": []any{bench}, "version": 0})
	c.ActingAs(owner).PutJSON(path, map[string]any{"name": "Stale", "items": []any{}, "version": 0}).AssertInvalid("items")
	c.ActingAs(owner).PutJSON(path, map[string]any{"name": "Odd", "items": []any{map[string]any{"id": "a", "kind": "spaceship"}}, "version": 1}).AssertInvalid("items")
	tests.Must(t, model.Refresh(c.Context(), &plan))
	if plan.Name != "Nook" || plan.Version != 1 || plan.Items.V[0].Label != "Bench" {
		t.Errorf("ended with %+v", plan)
	}
}

func TestAPlantComesWithItsCare(t *testing.T) {
	c := tests.New(t)
	c.TravelTo(time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC))
	owner, _ := tests.Household(t, c)

	c.ActingAs(owner).PostJSON("/things/picked", map[string]any{"pick": "Triffid"}).AssertInvalid("pick")
	c.ActingAs(owner).PostJSON("/things/picked", map[string]any{"pick": "Boston fern", "name": "Frond"})

	care, err := model.Query[models.Upkeep]().OrderBy("id").Get(c.Context())
	tests.Must(t, err)
	if len(care) != 2 || care[0].Name != "Check if Frond needs water" || care[1].DueOn.String() != "2027-03-01" {
		t.Errorf("Frond's care is %+v", care)
	}
}
