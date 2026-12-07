package mcp

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"

	"honeydew/actions"
	"honeydew/handlers/completions"
	"honeydew/handlers/entries"
	"honeydew/handlers/jobs"
	"honeydew/handlers/people"
	"honeydew/handlers/places"
	"honeydew/handlers/search"
	"honeydew/handlers/things"
	"honeydew/handlers/upkeep"
	"honeydew/models"
	"honeydew/starter"
)

// problem is something the model can read and put right.
type problem string

func (p problem) Error() string { return string(p) }

type tool struct {
	name        string
	description string
	reads       bool
	required    []string
	input       map[string]any
	run         func(context.Context, jsontext.Value) (any, error)
}

// None of the tools delete anything. That's left to a person in Honeydew.
var tools []tool

func init() {
	tools = []tool{
		{"house_overview", "The houses, the current house's rooms and people, and what needs doing in the next 14 days.", true, nil, nil, overview},
		{"search", "Search things, rooms, people, jobs, papers and the timeline. A matching fact, like a filter size, comes back as the answer.", true,
			[]string{"query"}, fields{"query": text("A few words, such as 'furnace filter'")}, find},
		{"get_room", "A room with its facts, things, upkeep and open jobs.", true, []string{"id"}, fields{"id": number("Room ID")}, getRoom},
		{"get_thing", "A thing with its facts, upkeep, jobs, papers and history.", true, []string{"id"}, fields{"id": number("Thing ID")}, getThing},
		{"get_job", "A job with its steps, costs and notes.", true, []string{"id"}, fields{"id": number("Job ID")}, getJob},
		{"list_todo", "Every open job and all upkeep, soonest first.", true, nil, nil, todo},
		{"list_timeline", "What's happened to the house, newest first.", true, nil,
			fields{"page": number("50 entries a page")}, timeline},
		{"list_catalog", "Common things and houseplants that can be added with their upkeep already worked out.", true, nil, nil, catalog},
		{"add_from_catalog", "Add something from list_catalog, with its upkeep.", false, []string{"pick"},
			fields{"pick": text("Its exact name in the catalog"), "name": text("What to call it here, such as a plant's nickname"), "place_id": number("Room ID")}, addFromCatalog},
		{"save_room", "Add a room, or change one by passing its id. " + partial, false, nil, fields{
			"id": number("Room ID, to change one"), "name": text("Name"), "floor": choice(models.Floors...), "facts": facts, "notes": text("Notes"),
		}, saveRoom},
		{"save_thing", "Add a thing in the house, or change one by passing its id. " + partial, false, nil, fields{
			"id": number("Thing ID, to change one"), "name": text("Name"), "place_id": number("Room ID"), "facts": facts,
			"maker": text("Maker"), "model": text("Model number"), "serial": text("Serial number"),
			"installed_on": day, "warranty_until": day, "retired_on": day, "notes": text("Notes"),
		}, saveThing},
		{"save_upkeep", "Add care that comes round again, or change it by passing its id. " + partial, false, nil, fields{
			"id": number("Upkeep ID, to change one"), "name": text("What needs doing"), "how": text("How to do it"),
			"thing_id": number("Thing ID"), "place_id": number("Room ID"), "every": number("How many units between times"), "unit": choice(models.Units...),
			"month": number("1 to 12, for yearly work tied to a month"), "from_month": number("1 to 12, first month of its season"),
			"to_month": number("1 to 12, last month of its season"), "due_on": day,
		}, saveUpkeep},
		{"complete_upkeep", "Mark upkeep done. It goes in the timeline and is scheduled for next time.", false, []string{"id"}, outcome, completeUpkeep},
		{"save_job", "Add a one-off job, or change one by passing its id. " + partial, false, nil, fields{
			"id": number("Job ID, to change one"), "name": text("What needs doing"), "stage": choice(models.StageTodo, models.StageWaiting, models.StageDoing),
			"waiting_on": text("What it's waiting on"), "due_on": day, "budget_cents": number("Budget in cents"), "thing_id": number("Thing ID"),
			"place_id": number("Room ID"), "person_id": number("Who's hired, a person ID"), "tags": list("string"), "notes": text("Notes"),
			"add_steps": list("string"), "finish_steps": list("integer"),
		}, saveJob},
		{"complete_job", "Mark a job done. It goes in the timeline.", false, []string{"id"}, outcome, completeJob},
		{"add_note", "Write something in the timeline: a repair, a purchase, something noticed. With a job_id it counts toward that job's cost.", false,
			[]string{"title", "happened_on"}, fields{
				"title": text("What happened"), "happened_on": day, "body": text("Details"), "cost_cents": number("Cost in cents"), "thing_id": number("Thing ID"),
				"place_id": number("Room ID"), "job_id": number("Job ID"), "person_id": number("Who did it, a person ID"),
			}, addNote},
		{"save_person", "Add someone the house calls, or change them by passing their id. " + partial, false, nil, fields{
			"id": number("Person ID, to change one"), "name": text("Name"), "trade": text("What they do"), "company": text("Company"),
			"phone": text("Phone"), "email": text("Email"), "notes": text("Notes"),
		}, savePerson},
		{"list_plans", "The house's floor plans.", true, nil, nil, listPlans},
		{"get_plan", "A floor plan's drawing, in inches. " + drawing, true, []string{"id"}, fields{"id": number("Plan ID")}, getPlan},
		{"save_plan", "Draw a new floor plan, or replace an existing one's drawing by passing its id and the version you read. Get the plan first and keep what shouldn't change. " + drawing, false,
			[]string{"items"}, fields{
				"id": number("Plan ID, to redraw one"), "version": number("The version from get_plan"), "name": text("Name"),
				"place_id": number("Room ID"), "job_id": number("Job ID"), "items": map[string]any{"type": "array", "items": object(fields{
					"id": text("Unique in the plan"), "kind": choice(models.PlanKinds...), "label": text("Shown on the item"),
					"x": number("Inches"), "y": number("Inches"), "x2": number("Inches"), "y2": number("Inches"),
					"w": number("Width in inches"), "h": number("Depth in inches"), "angle": number("Degrees, clockwise"),
				}, []string{"id", "kind", "x", "y"})},
			}, savePlan},
	}
}

const (
	partial = "When changing one, send only what changes."
	drawing = "x grows to the right and y grows down. Walls and lines run from x,y to x2,y2; lines are dashed, for things like " +
		"a ceiling slope. Doors, windows and boxes (furniture, or anything that takes up space) are centered on x,y, w wide, " +
		"h deep, turned by angle. A door or window sits on a wall with the wall's angle. Notes are text at x,y."
)

type fields = map[string]any

func text(description string) any   { return fields{"type": "string", "description": description} }
func number(description string) any { return fields{"type": "number", "description": description} }
func choice(values ...string) any   { return fields{"type": "string", "enum": values} }
func list(of string) any            { return fields{"type": "array", "items": fields{"type": of}} }

func object(properties fields, required []string) fields {
	if required == nil {
		required = []string{}
	}

	return fields{"type": "object", "properties": properties, "required": required}
}

var (
	day   = fields{"type": "string", "description": "A date, such as 2026-12-06"}
	facts = fields{
		"type":        "array",
		"description": "Things worth looking up later, such as Filter size or Wall color. These are merged by label; an empty value removes one.",
		"items":       object(fields{"label": text("What it is"), "value": text("The answer")}, []string{"label", "value"}),
	}
	outcome = fields{
		"id": number("ID"), "on": fields{"type": "string", "description": "When it was done, such as 2026-12-06. Today if left out."},
		"body": text("Notes"), "cost_cents": number("Cost in cents"), "person_id": number("Who did it, a person ID"),
	}
)

func describe() []fields {
	described := []fields{}
	for _, tool := range tools {
		properties := fields{"house_id": number("Only for a house other than the current one")}
		for name, field := range tool.input {
			properties[name] = field
		}
		described = append(described, fields{
			"name": tool.name, "description": tool.description, "inputSchema": object(properties, tool.required),
			"annotations": fields{"readOnlyHint": tool.reads, "destructiveHint": false, "openWorldHint": false},
		})
	}

	return described
}

// read fills input from the arguments, over whatever it already holds.
func read(arguments jsontext.Value, input any) error {
	if err := json.Unmarshal(arguments, input); err != nil {
		return problem("The arguments don't fit: " + err.Error())
	}

	return nil
}

type byID struct {
	ID int64 `json:"id"`
}

// save adds or changes a record through the same form, rules and links the pages use. Changing one
// starts from the record as it is, so the arguments need only hold what changes.
func save[T any, F any](ctx context.Context, arguments jsontext.Value, record *T, form *F, links func(*F) models.Links, fill func(*F, *T)) (bool, error) {
	var input byID
	if err := read(arguments, &input); err != nil {
		return false, err
	}
	if input.ID != 0 {
		found, err := models.Mine[T](ctx).WhereEq("id", input.ID).First(ctx)
		if err != nil {
			return false, err
		}
		*record = found
		now, err := json.Marshal(found)
		if err != nil {
			return false, err
		}
		if err := json.Unmarshal(now, form); err != nil {
			return false, err
		}
	}
	if err := read(arguments, form); err != nil {
		return false, err
	}
	if err := check(ctx, form, links(form)); err != nil {
		return false, err
	}
	fill(form, record)

	return input.ID != 0, nil
}

func check[F any](ctx context.Context, form *F, links models.Links) error {
	failed, err := validation.Validate(ctx, form)
	if err != nil {
		return err
	}
	if len(failed) > 0 {
		return problem(fmt.Sprint(failed))
	}
	if field, err := links.Check(ctx); err != nil {
		return err
	} else if field != "" {
		return problem(field + " isn't in this house.")
	}

	return nil
}

func write[T any](ctx context.Context, record *T, changing bool) (any, error) {
	if changing {
		return record, model.Save(ctx, record)
	}

	return record, model.Create(ctx, record)
}

// merge applies changed facts to the ones already there, by label.
func merge(now, changed []models.Fact) []models.Fact {
	merged := slices.Clone(now)
	for _, fact := range changed {
		at := slices.IndexFunc(merged, func(old models.Fact) bool { return strings.EqualFold(old.Label, fact.Label) })
		switch {
		case at >= 0 && fact.Value == "":
			merged = slices.Delete(merged, at, at+1)
		case at >= 0:
			merged[at].Value = fact.Value
		case fact.Value != "":
			merged = append(merged, fact)
		}
	}

	return merged
}

type changedFacts struct {
	Facts []models.Fact `json:"facts"`
}

func overview(ctx context.Context, _ jsontext.Value) (any, error) {
	needs, err := actions.Need(ctx, 14)
	if err != nil {
		return nil, err
	}
	called, err := models.Mine[models.Person](ctx).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	houses, err := model.Query[models.House]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return fields{"today": models.Today(ctx), "current_house": models.CurrentHouse(ctx), "houses": houses, "needs": needs, "people": called}, nil
}

func find(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input struct {
		Query string `json:"query"`
	}
	if err := read(arguments, &input); err != nil {
		return nil, err
	}

	return search.Find(ctx, input.Query)
}

func getRoom(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input byID
	if err := read(arguments, &input); err != nil {
		return nil, err
	}
	place, err := models.Mine[models.Place](ctx).WhereEq("id", input.ID).First(ctx)
	if err != nil {
		return nil, err
	}

	return places.Contents(ctx, &place)
}

func getThing(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input byID
	if err := read(arguments, &input); err != nil {
		return nil, err
	}
	thing, err := models.Mine[models.Thing](ctx).With("place").WhereEq("id", input.ID).First(ctx)
	if err != nil {
		return nil, err
	}

	return things.Contents(ctx, &thing)
}

func getJob(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input byID
	if err := read(arguments, &input); err != nil {
		return nil, err
	}
	job, err := models.Mine[models.Job](ctx).With("thing", "place", "person", "steps").WhereEq("id", input.ID).First(ctx)
	if err != nil {
		return nil, err
	}

	return jobs.Contents(ctx, &job)
}

func todo(ctx context.Context, _ jsontext.Value) (any, error) {
	needs, err := actions.Need(ctx, 36500)

	return fields{"today": models.Today(ctx), "upkeep": needs.Upkeep, "jobs": needs.Jobs}, err
}

func timeline(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input struct {
		Page int `json:"page"`
	}
	if err := read(arguments, &input); err != nil {
		return nil, err
	}

	return models.Mine[models.Entry](ctx).With("thing", "place", "person").OrderByDesc("happened_on").OrderByDesc("id").
		Limit(50).Offset(50 * max(input.Page-1, 0)).Get(ctx)
}

func catalog(context.Context, jsontext.Value) (any, error) {
	return starter.Catalog(), nil
}

func addFromCatalog(ctx context.Context, arguments jsontext.Value) (any, error) {
	var form things.FromCatalog
	if err := read(arguments, &form); err != nil {
		return nil, err
	}
	if err := check(ctx, &form, models.Links{PlaceID: form.PlaceID}); err != nil {
		return nil, err
	}
	name := ""
	if form.Name != nil {
		name = *form.Name
	}
	thing, err := starter.Add(ctx, form.Pick, name, form.PlaceID)
	if err != nil {
		return nil, err
	}
	if thing == nil {
		return nil, problem("The catalog doesn't have that. list_catalog has the exact names.")
	}

	return things.Contents(ctx, thing)
}

func saveRoom(ctx context.Context, arguments jsontext.Value) (any, error) {
	var changed changedFacts
	if err := read(arguments, &changed); err != nil {
		return nil, err
	}
	place := models.Place{HouseID: models.CurrentHouse(ctx).ID}
	changing, err := save(ctx, arguments, &place, &places.Form{Floor: "main"},
		func(*places.Form) models.Links { return models.Links{} },
		func(form *places.Form, place *models.Place) {
			form.Facts = merge(place.Facts.V, changed.Facts)
			form.Fill(place)
		})
	if err != nil {
		return nil, err
	}
	if !changing {
		if place.Position, err = places.Last(ctx); err != nil {
			return nil, err
		}
	}

	return write(ctx, &place, changing)
}

func saveThing(ctx context.Context, arguments jsontext.Value) (any, error) {
	var changed changedFacts
	if err := read(arguments, &changed); err != nil {
		return nil, err
	}
	thing := models.Thing{HouseID: models.CurrentHouse(ctx).ID}
	changing, err := save(ctx, arguments, &thing, &things.Form{},
		func(form *things.Form) models.Links { return models.Links{PlaceID: form.PlaceID} },
		func(form *things.Form, thing *models.Thing) {
			form.Facts = merge(thing.Facts.V, changed.Facts)
			form.Fill(thing)
		})
	if err != nil {
		return nil, err
	}

	return write(ctx, &thing, changing)
}

func saveUpkeep(ctx context.Context, arguments jsontext.Value) (any, error) {
	item := models.Upkeep{HouseID: models.CurrentHouse(ctx).ID}
	changing, err := save(ctx, arguments, &item, &upkeep.Form{Every: 1, Unit: "months", DueOn: models.Today(ctx)},
		func(form *upkeep.Form) models.Links {
			return models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID}
		},
		(*upkeep.Form).Fill)
	if err != nil {
		return nil, err
	}

	return write(ctx, &item, changing)
}

func savePerson(ctx context.Context, arguments jsontext.Value) (any, error) {
	person := models.Person{HouseID: models.CurrentHouse(ctx).ID}
	changing, err := save(ctx, arguments, &person, &people.Form{},
		func(*people.Form) models.Links { return models.Links{} }, (*people.Form).Fill)
	if err != nil {
		return nil, err
	}

	return write(ctx, &person, changing)
}

func addNote(ctx context.Context, arguments jsontext.Value) (any, error) {
	var form entries.Form
	if err := read(arguments, &form); err != nil {
		return nil, err
	}
	if err := check(ctx, &form, models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID, JobID: form.JobID, PersonID: form.PersonID}); err != nil {
		return nil, err
	}
	if form.HappenedOn.After(models.Today(ctx)) {
		return nil, problem("happened_on hasn't happened yet.")
	}

	entry := entries.New(ctx, &form)

	return write(ctx, &entry, false)
}

func saveJob(ctx context.Context, arguments jsontext.Value) (any, error) {
	var steps struct {
		Add    []string `json:"add_steps"`
		Finish []int64  `json:"finish_steps"`
	}
	if err := read(arguments, &steps); err != nil {
		return nil, err
	}

	job := models.Job{HouseID: models.CurrentHouse(ctx).ID}
	changing, err := save(ctx, arguments, &job, &jobs.Form{Stage: models.StageTodo},
		func(form *jobs.Form) models.Links {
			return models.Links{ThingID: form.ThingID, PlaceID: form.PlaceID, PersonID: form.PersonID}
		},
		(*jobs.Form).Fill)
	if err != nil {
		return nil, err
	}
	if _, err := write(ctx, &job, changing); err != nil {
		return nil, err
	}

	for _, name := range steps.Add {
		name = strings.TrimSpace(name)
		if name == "" || len(name) > 200 {
			return nil, problem("A step needs 1 to 200 characters.")
		}
		if err := model.Create(ctx, &models.JobStep{JobID: job.ID, Name: name}); err != nil {
			return nil, err
		}
	}
	for _, id := range steps.Finish {
		step, err := model.Query[models.JobStep]().WhereEq("job_id", job.ID).WhereEq("id", id).First(ctx)
		if err != nil {
			return nil, err
		}
		step.Done = true
		if err := model.Save(ctx, &step); err != nil {
			return nil, err
		}
	}

	return getJob(ctx, jsontext.Value(fmt.Sprintf(`{"id":%d}`, job.ID)))
}

func finished(ctx context.Context, arguments jsontext.Value) (int64, actions.Outcome, error) {
	var input byID
	var form completions.Form
	if err := read(arguments, &input); err != nil {
		return 0, actions.Outcome{}, err
	}
	if err := read(arguments, &form); err != nil {
		return 0, actions.Outcome{}, err
	}
	if err := check(ctx, &form, models.Links{PersonID: form.PersonID}); err != nil {
		return 0, actions.Outcome{}, err
	}

	on := models.Today(ctx)
	if form.On != nil && form.On.After(on) {
		return 0, actions.Outcome{}, problem("on hasn't happened yet.")
	}
	if form.On != nil {
		on = *form.On
	}

	return input.ID, actions.Outcome{On: on, Body: form.Body, CostCents: form.CostCents, PersonID: form.PersonID}, nil
}

func completeUpkeep(ctx context.Context, arguments jsontext.Value) (any, error) {
	id, outcome, err := finished(ctx, arguments)
	if err != nil {
		return nil, err
	}
	item, err := models.Mine[models.Upkeep](ctx).WhereEq("id", id).First(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := actions.CompleteUpkeep(ctx, &item, outcome); err != nil {
		return nil, err
	}

	return item, nil
}

func completeJob(ctx context.Context, arguments jsontext.Value) (any, error) {
	id, outcome, err := finished(ctx, arguments)
	if err != nil {
		return nil, err
	}
	job, err := models.Mine[models.Job](ctx).WhereNe("stage", models.StageDone).WhereEq("id", id).First(ctx)
	if err != nil {
		return nil, err
	}
	if err := actions.FinishJob(ctx, &job, outcome); err != nil {
		return nil, err
	}

	return job, nil
}

func listPlans(ctx context.Context, _ jsontext.Value) (any, error) {
	plans, err := models.Mine[models.Plan](ctx).With("place").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	listed := []fields{}
	for _, plan := range plans {
		listed = append(listed, fields{"id": plan.ID, "name": plan.Name, "place_id": plan.PlaceID, "job_id": plan.JobID, "items": len(plan.Items.V)})
	}

	return listed, nil
}

func getPlan(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input byID
	if err := read(arguments, &input); err != nil {
		return nil, err
	}

	return models.Mine[models.Plan](ctx).WhereEq("id", input.ID).First(ctx)
}

func savePlan(ctx context.Context, arguments jsontext.Value) (any, error) {
	var input struct {
		byID
		Version int64             `json:"version"`
		Name    string            `json:"name"`
		PlaceID *int64            `json:"place_id"`
		JobID   *int64            `json:"job_id"`
		Items   []models.PlanItem `json:"items"`
	}
	if err := read(arguments, &input); err != nil {
		return nil, err
	}
	if field, err := (models.Links{PlaceID: input.PlaceID, JobID: input.JobID}).Check(ctx); err != nil {
		return nil, err
	} else if field != "" {
		return nil, problem(field + " isn't in this house.")
	}
	if len(input.Name) > 100 {
		return nil, problem("A plan's name can be 100 characters.")
	}

	plan := models.Plan{HouseID: models.CurrentHouse(ctx).ID, Name: "New plan"}
	if input.ID != 0 {
		found, err := models.Mine[models.Plan](ctx).WhereEq("id", input.ID).First(ctx)
		if err != nil {
			return nil, err
		}
		plan = found
	}
	if input.Name != "" {
		plan.Name = input.Name
	}
	if input.PlaceID != nil {
		plan.PlaceID = input.PlaceID
	}
	if input.JobID != nil {
		plan.JobID = input.JobID
	}
	plan.Items.V = input.Items

	if input.ID == 0 {
		if wrong := models.ProblemWith(plan.Items.V); wrong != "" {
			return nil, problem(wrong)
		}

		return write(ctx, &plan, false)
	}
	wrong, err := actions.SavePlan(ctx, &plan, input.Version)
	if err != nil {
		return nil, err
	}
	if wrong != "" {
		return nil, problem(wrong)
	}

	return plan, nil
}
