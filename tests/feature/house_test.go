package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/model"

	"honeydew/models"
	"honeydew/tests"
)

func TestTheFirstVisitSetsUpTheOwnerAndAHouse(t *testing.T) {
	c := tests.New(t)
	c.TravelTo(time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC))

	c.Get("/").AssertRedirect("/login")
	c.Get("/login").AssertRedirect("/setup")
	c.Get("/setup").AssertOK()
	code, _, err := cache.Get[string](c.Context(), "setup:code")
	tests.Must(t, err)

	owner := map[string]any{"code": "wrong", "name": "Olive", "email": "Olive@Home.test", "password": "correct horse"}
	c.Post("/setup", url.Values{"code": {"wrong"}, "name": {"Olive"}, "email": {"olive@home.test"}, "password": {"correct horse"}}).AssertInvalid("code")
	owner["code"] = code
	c.PostJSON("/setup", owner).AssertRedirect("/houses/create")
	c.Get("/").AssertRedirect("/houses/create")

	c.PostJSON("/houses", map[string]any{
		"name": "Home", "timezone": "America/Detroit",
		"rooms": []string{"Kitchen", "Utility room"}, "things": []string{"Furnace", "Dishwasher", "Gutters"},
	}).AssertRedirect("/")

	furnace, err := model.Query[models.Thing]().With("place").WhereEq("name", "Furnace").First(c.Context())
	tests.Must(t, err)
	if furnace.Place == nil || furnace.Place.Name != "Utility room" {
		t.Errorf("the furnace is in %+v", furnace.Place)
	}
	gutters, err := model.Query[models.Upkeep]().WhereEq("name", "Clean the gutters").First(c.Context())
	tests.Must(t, err)
	if gutters.DueOn.String() != "2027-11-01" {
		t.Errorf("gutters are first due %s", gutters.DueOn)
	}

	rooms := c.Get("/").AssertOK().AssertInertia("Home").Prop[[]map[string]any]("rooms")
	lit := []string{}
	for _, room := range rooms {
		if room["due"].(float64) > 0 {
			lit = append(lit, room["name"].(string))
		}
	}
	if strings.Join(lit, ",") != "Utility room" {
		t.Errorf("the lights are on in %v", lit)
	}
}

func TestDoingUpkeepWritesItDownAndReschedulesIt(t *testing.T) {
	c := tests.New(t)
	c.TravelTo(time.Date(2026, 12, 7, 2, 0, 0, 0, time.UTC)) // Still December 6 in Michigan...
	owner, house := tests.Household(t, c)
	upkeep := models.Upkeep{HouseID: house.ID, Name: "Change the filter", Every: 3, Unit: "months", DueOn: tests.Date(t, "2026-12-01")}
	tests.Must(t, model.Create(c.Context(), &upkeep))
	path := fmt.Sprintf("/upkeep/%d/done", upkeep.ID)

	c.ActingAs(owner).PostJSON(path, map[string]any{"on": "2026-12-07"}).AssertInvalid("on")
	c.ActingAs(owner).PostJSON(path, map[string]any{"cost_cents": 1899})

	tests.Must(t, model.Refresh(c.Context(), &upkeep))
	if upkeep.DueOn.String() != "2027-03-06" {
		t.Errorf("next due %s", upkeep.DueOn)
	}
	entry, err := model.Query[models.Entry]().First(c.Context())
	tests.Must(t, err)
	if entry.HappenedOn.String() != "2026-12-06" || *entry.CostCents != 1899 || *entry.RecordedBy != "Olive" {
		t.Errorf("wrote down %+v", entry)
	}

	// Remembering an older time is history; it doesn't change what's next.
	c.ActingAs(owner).PostJSON(path, map[string]any{"on": "2025-06-01"})
	tests.Must(t, model.Refresh(c.Context(), &upkeep))
	if upkeep.DueOn.String() != "2027-03-06" || upkeep.LastDoneOn.String() != "2026-12-06" {
		t.Errorf("after backfilling: due %s, last done %s", upkeep.DueOn, upkeep.LastDoneOn)
	}

	c.ActingAs(owner).Delete(fmt.Sprintf("/entries/%d", entry.ID))
	tests.Must(t, model.Refresh(c.Context(), &upkeep))
	if upkeep.DueOn.String() != "2026-12-01" || upkeep.LastDoneOn.String() != "2025-06-01" {
		t.Errorf("after undoing: due %s, last done %s", upkeep.DueOn, upkeep.LastDoneOn)
	}
}

func TestAJobFinishesIntoTheTimelineAndCanReopen(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	form := map[string]any{"name": "Finish the attic nook", "stage": "waiting", "waiting_on": "drywall", "budget_cents": 250000}

	c.ActingAs(owner).PostJSON("/jobs", map[string]any{"name": "Sneaky", "stage": "done"}).AssertInvalid("stage")
	c.ActingAs(owner).PostJSON("/jobs", form)
	job, err := model.Query[models.Job]().First(c.Context())
	tests.Must(t, err)
	path := fmt.Sprintf("/jobs/%d", job.ID)

	c.ActingAs(owner).PostJSON(path+"/steps", map[string]any{"name": "Insulate"})
	c.ActingAs(owner).PostJSON(path+"/done", map[string]any{"body": "Looks great"})
	c.ActingAs(owner).PostJSON(path+"/done", map[string]any{}).AssertNotFound()
	tests.Must(t, model.Refresh(c.Context(), &job))
	if job.Stage != models.StageDone || job.FinishedOn == nil || job.WaitingOn != nil {
		t.Errorf("finished as %+v", job)
	}
	c.ActingAs(owner).Get(path).AssertOK().AssertInertia("Jobs/Show")

	form["stage"] = "doing"
	c.ActingAs(owner).PutJSON(path, form)
	tests.Must(t, model.Refresh(c.Context(), &job))
	if job.Stage != models.StageDoing || job.FinishedOn != nil {
		t.Errorf("reopened as %+v", job)
	}
}

func TestSearchAnswersWithTheFact(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	c.ActingAs(owner).PostJSON("/things", map[string]any{
		"name": "Furnace", "facts": []map[string]string{{"label": "Filter size", "value": "16x25x4"}, {"label": "", "value": ""}},
	})

	results := c.ActingAs(owner).Get("/search?q=furnace+filter").Prop[[]map[string]any]("results")
	if len(results) != 1 || results[0]["answer"] != "Filter size: 16x25x4" {
		t.Errorf("found %v", results)
	}
}

func TestOneHouseCannotReachAnothersRecords(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	cabin := tests.House(t, c, "Cabin")
	stove := models.Thing{HouseID: cabin.ID, Name: "Wood stove"}
	stove.Facts.V = []models.Fact{}
	tests.Must(t, model.Create(c.Context(), &stove))
	path := fmt.Sprintf("/things/%d", stove.ID)

	c.ActingAs(owner).Get(path).AssertNotFound()
	c.ActingAs(owner).PostJSON("/jobs", map[string]any{"name": "Sweep", "stage": "todo", "thing_id": stove.ID}).AssertInvalid("thing_id")

	c.ActingAs(owner).Post(fmt.Sprintf("/houses/%d/current", cabin.ID), nil).AssertRedirect("/")
	tests.Must(t, model.Refresh(c.Context(), owner))
	c.ActingAs(owner).Get(path).AssertOK()
}

func TestInvitationsWorkOnceAndOnlyOwnersMakeThem(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	home := c.ActingAs(owner)
	link := home.PostJSON("/settings/invitations", map[string]any{"name": "Hank"}).Flash[string]("invitation_url")
	_, token, found := strings.Cut(link, "/join/")
	if !found {
		t.Fatalf("the invitation link is %q", link)
	}

	guest := c.NewBrowser()
	guest.Get("/join/nonsense").AssertNotFound()
	guest.Get("/join/" + token).AssertOK()
	guest.PostJSON("/join/"+token, map[string]any{"name": "Hank", "email": "hank@home.test", "password": "correct horse"}).AssertRedirect("/")
	c.NewBrowser().Get("/join/" + token).AssertNotFound()

	guest.PostJSON("/settings/invitations", map[string]any{"name": "Eve"}).AssertForbidden()
	guest.Get("/settings/house/file").AssertForbidden()
	guest.Delete(fmt.Sprintf("/settings/members/%d", owner.ID)).AssertForbidden()
}

func TestTheCalendarFeedShowsOverdueWorkToday(t *testing.T) {
	c := tests.New(t)
	c.TravelTo(time.Date(2026, 12, 6, 17, 0, 0, 0, time.UTC))
	_, house := tests.Household(t, c)
	how := "Salt, then water;\nstir " + strings.Repeat("é", 80)
	tests.Must(t, model.Create(c.Context(), &models.Upkeep{HouseID: house.ID, Name: "Softener", How: &how, Every: 1, Unit: "months", DueOn: tests.Date(t, "2026-11-01")}))

	c.Get("/calendar/nonsense/house.ics").AssertNotFound()
	body := c.Get("/calendar/" + house.CalendarToken + "/house.ics").AssertOK().Body
	for _, want := range []string{"DTSTART;VALUE=DATE:20261206\r\n", `Salt\, then water\;\nstir`} {
		if !strings.Contains(body, want) {
			t.Errorf("the feed is missing %q:\n%s", want, body)
		}
	}
	for line := range strings.SplitSeq(body, "\r\n") {
		if len(line) > 75 {
			t.Errorf("a line is %d bytes long: %s", len(line), line)
		}
	}
}
