// Package starter is what Honeydew suggests for a new house: the rooms most houses have, the
// things worth recording, and the upkeep each one needs. Picking from it fills in a useful record
// in a few minutes; everything in it can be changed or deleted afterwards.
package starter

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"honeydew/models"
)

type Room struct {
	Name  string `json:"name"`
	Floor string `json:"floor"`
	// Usual rooms start out ticked.
	Usual bool `json:"usual"`
}

type Thing struct {
	Name string `json:"name"`
	// Rooms are where the thing usually is. It goes in the first one the house has.
	Rooms []string `json:"-"`
	// Facts are labels to fill in, or "Label: value" when the answer is known.
	Facts  []string `json:"-"`
	Upkeep []Upkeep `json:"-"`
	Usual  bool     `json:"usual"`
}

type Upkeep struct {
	Name  string
	How   string
	Every int64
	Unit  string
	Month time.Month
	// First is how many days after moving in to Honeydew the upkeep first comes due. Nobody
	// knows when anything was last done, so safety comes first and the rest is spread out.
	First int
	// From and To keep it to a season.
	From, To time.Month
}

var Rooms = []Room{
	{"Attic", "attic", true},
	{"Primary bedroom", "second", true},
	{"Bedroom", "second", true},
	{"Bathroom", "second", true},
	{"Living room", "main", true},
	{"Kitchen", "main", true},
	{"Dining room", "main", false},
	{"Half bath", "main", false},
	{"Laundry", "main", false},
	{"Office", "main", false},
	{"Garage", "main", true},
	{"Utility room", "basement", true},
	{"Family room", "basement", false},
	{"Workshop", "basement", false},
	{"Crawl space", "basement", false},
	{"Roof and gutters", "outside", true},
	{"Yard", "outside", true},
	{"Deck or patio", "outside", false},
}

var utility = []string{"Utility room", "Crawl space", "Garage", "Laundry"}

var Things = []Thing{
	{"Furnace", utility, []string{"Filter size"}, []Upkeep{
		{"Change the furnace filter", "Slide the old one out, match the size printed on its edge, and point the arrow toward the furnace.", 3, "months", 0, 0, 0, 0},
		{"Furnace tune-up", "Have it cleaned and checked before the first cold week.", 1, "years", time.September, 0, 0, 0},
	}, true},
	{"Air conditioner", []string{"Yard"}, []string{"Breaker number"}, []Upkeep{
		{"Rinse the outdoor AC unit", "Turn the power off at the disconnect, clear leaves away, and rinse the fins gently with a hose.", 1, "years", time.May, 0, 0, 0},
	}, true},
	{"Boiler", utility, []string{"Normal pressure"}, []Upkeep{
		{"Boiler service", "Have it cleaned and the pressure checked before heating season.", 1, "years", time.September, 0, 0, 0},
	}, false},
	{"Water heater", utility, []string{"Shutoff location", "Size"}, []Upkeep{
		{"Flush the water heater", "Follow the manual for your model. Tankless units need descaling instead. If an old tank has never been flushed, ask a plumber first.", 1, "years", 0, 45, 0, 0},
	}, true},
	{"Smoke and CO alarms", nil, []string{"Battery type", "Replace by"}, []Upkeep{
		{"Test the smoke and CO alarms", "Hold the test button on each one until it sounds.", 1, "months", 0, 0, 0, 0},
		{"Check the dates on the alarms", "Smoke alarms are replaced 10 years after the date on the back. CO alarms vary, so go by their label.", 1, "years", 0, 14, 0, 0},
	}, true},
	{"Electrical panel", utility, []string{"Main breaker"}, []Upkeep{
		{"Test the GFCI outlets", "Press test, check the outlet is dead, then press reset. Bathrooms, kitchen, garage and outside.", 3, "months", 0, 21, 0, 0},
	}, true},
	{"Main water shutoff", utility, []string{"Where it is", "Which way closes it"}, []Upkeep{
		{"Turn the main water shutoff", "Close it and open it again so it still moves the day you need it. Don't force a stuck one; have it looked at.", 1, "years", 0, 60, 0, 0},
	}, true},
	{"Sump pump", utility, []string{"Discharge location"}, []Upkeep{
		{"Test the sump pump", "Pour a bucket of water in the pit and watch it switch on, drain, and switch off.", 3, "months", 0, 7, 0, 0},
	}, false},
	{"Water softener", utility, []string{"Salt type", "Hardness setting"}, []Upkeep{
		{"Check the softener salt", "Keep it at least a third full and break up any crust.", 1, "months", 0, 10, 0, 0},
	}, false},
	{"Well", []string{"Yard"}, []string{"Depth", "Pressure switch"}, []Upkeep{
		{"Test the well water", "Send a sample to a certified lab for bacteria and nitrates at least.", 1, "years", time.April, 0, 0, 0},
	}, false},
	{"Septic tank", []string{"Yard"}, []string{"Tank location", "Tank size"}, []Upkeep{
		{"Have the septic tank inspected", "Pumping is usually needed every three to five years; the inspector can tell you.", 3, "years", 0, 90, 0, 0},
	}, false},
	{"Refrigerator", []string{"Kitchen"}, []string{"Water filter part"}, []Upkeep{
		{"Change the fridge water filter", "Skip this one if yours doesn't have a filter.", 6, "months", 0, 30, 0, 0},
		{"Vacuum the fridge coils", "Unplug it first. They're behind the bottom grille or on the back.", 1, "years", 0, 75, 0, 0},
	}, true},
	{"Dishwasher", []string{"Kitchen"}, nil, []Upkeep{
		{"Clean the dishwasher filter", "Twist it out from under the bottom rack and rinse it.", 1, "months", 0, 17, 0, 0},
	}, true},
	{"Range hood", []string{"Kitchen"}, []string{"Bulb type", "Filter size"}, []Upkeep{
		{"Wash the range hood filter", "Soak metal filters in hot soapy water. Charcoal ones are replaced.", 3, "months", 0, 35, 0, 0},
	}, false},
	{"Dryer", []string{"Laundry", "Utility room", "Garage"}, []string{"Vent exits at"}, []Upkeep{
		{"Clear the dryer vent", "Lint here is a fire risk. Clean the duct all the way to the flap outside.", 1, "years", 0, 5, 0, 0},
	}, true},
	{"Washing machine", []string{"Laundry", "Utility room", "Garage"}, nil, []Upkeep{
		{"Check the washer hoses", "Look for bulges, cracks and rust at the ends. Replace them if you see any.", 1, "years", 0, 25, 0, 0},
	}, true},
	{"Fireplace or wood stove", []string{"Living room", "Family room"}, nil, []Upkeep{
		{"Chimney inspection", "Have it inspected, and swept if needed, before the first fire.", 1, "years", time.September, 0, 0, 0},
	}, false},
	{"Garage door", []string{"Garage"}, []string{"Remote battery"}, []Upkeep{
		{"Test the garage door reverse", "Lay a piece of two-by-four flat under the door and close it. It should touch the wood and go back up.", 1, "months", 0, 12, 0, 0},
	}, true},
	{"Gutters", []string{"Roof and gutters", "Yard"}, nil, []Upkeep{
		{"Clean the gutters", "After most of the leaves are down. Check the downspouts run clear.", 1, "years", time.November, 0, 0, 0},
		{"Spring gutter check", "Clear seeds and grit, and look for sagging runs.", 1, "years", time.May, 0, 0, 0},
	}, true},
	{"Roof", []string{"Roof and gutters"}, []string{"Material", "Shingle color"}, []Upkeep{
		{"Look over the roof", "From the ground, with binoculars. Look for missing shingles and lifted flashing.", 1, "years", time.April, 0, 0, 0},
	}, true},
	{"Outdoor faucets that can freeze", []string{"Yard"}, []string{"Indoor shutoff"}, []Upkeep{
		{"Shut off the outdoor faucets", "Take the hoses off, close the inside valve, and open the outside tap to drain.", 1, "years", time.October, 0, 0, 0},
	}, false},
	{"Sprinkler system", []string{"Yard"}, []string{"Controller location", "Zones"}, []Upkeep{
		{"Blow out the sprinklers", "Before the first hard freeze.", 1, "years", time.October, 0, 0, 0},
		{"Start up the sprinklers", "Open the valve slowly and walk every zone.", 1, "years", time.May, 0, 0, 0},
	}, false},
}

// Fill adds the picked rooms, and the picked things with their upkeep, to the current house.
func Fill(ctx context.Context, rooms, things []string) error {
	today := models.Today(ctx)
	places := map[string]int64{}

	for position, room := range Rooms {
		if !contains(rooms, room.Name) {
			continue
		}
		place := models.Place{
			HouseID: models.CurrentHouse(ctx).ID, Name: room.Name, Floor: room.Floor, Position: int64(position),
			Facts: db.JSON[[]models.Fact]{V: []models.Fact{}},
		}
		if err := model.Create(ctx, &place); err != nil {
			return err
		}
		places[room.Name] = place.ID
	}

	for _, item := range Things {
		if !contains(things, item.Name) {
			continue
		}
		if err := add(ctx, item, places, today); err != nil {
			return err
		}
	}

	return nil
}

func add(ctx context.Context, item Thing, places map[string]int64, today date.Date) error {
	thing := models.Thing{Name: item.Name}
	if item.Name == "Outdoor faucets that can freeze" {
		thing.Name = "Outdoor faucets"
	}
	for _, room := range item.Rooms {
		if id, ok := places[room]; ok {
			thing.PlaceID = &id
			break
		}
	}

	return create(ctx, item, &thing, today)
}

// Add adds something from the catalog to the current house, in a place and under a name of the
// member's choosing. It returns nil when the catalog has no such thing.
func Add(ctx context.Context, name, called string, placeID *int64) (*models.Thing, error) {
	for _, group := range Catalog() {
		for _, item := range group.Things {
			if item.Name != name {
				continue
			}
			thing := models.Thing{Name: called, PlaceID: placeID}
			if called == "" {
				thing.Name = item.Name
			}

			return &thing, db.Transaction(ctx, func(ctx context.Context) error {
				return create(ctx, item, &thing, models.Today(ctx))
			})
		}
	}

	return nil, nil
}

func create(ctx context.Context, item Thing, thing *models.Thing, today date.Date) error {
	thing.HouseID = models.CurrentHouse(ctx).ID
	thing.Facts.V = []models.Fact{}
	for _, label := range item.Facts {
		label, value, _ := strings.Cut(label, ": ")
		thing.Facts.V = append(thing.Facts.V, models.Fact{Label: label, Value: value})
	}
	if err := model.Create(ctx, thing); err != nil {
		return err
	}

	for _, care := range item.Upkeep {
		upkeep := models.Upkeep{
			HouseID: thing.HouseID, ThingID: &thing.ID, Name: strings.ReplaceAll(care.Name, "{it}", thing.Name), How: &care.How,
			Every: care.Every, Unit: care.Unit, DueOn: today.AddDays(care.First),
		}
		if care.Month != 0 {
			upkeep.Month = new(int64(care.Month))
			upkeep.DueOn = nextMonth(today, care.Month)
		}
		if care.From != 0 {
			upkeep.FromMonth, upkeep.ToMonth = new(int64(care.From)), new(int64(care.To))
			upkeep.DueOn = upkeep.InSeason(upkeep.DueOn)
		}
		if err := model.Create(ctx, &upkeep); err != nil {
			return err
		}
	}

	return nil
}

// nextMonth is the start of the next such month, or today when it's that month now.
func nextMonth(today date.Date, month time.Month) date.Date {
	if today.Month == month {
		return today
	}
	first := date.Date{Year: today.Year, Month: month, Day: 1}
	if first.Before(today) {
		first = first.AddYears(1)
	}

	return first
}

func contains(list []string, name string) bool {
	for _, item := range list {
		if item == name {
			return true
		}
	}

	return false
}
