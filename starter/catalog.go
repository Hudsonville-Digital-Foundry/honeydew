package starter

import "time"

// Group is a section of the catalog.
type Group struct {
	Name   string  `json:"name"`
	Things []Thing `json:"things"`
}

// Catalog is everything that can be added with its upkeep already worked out.
func Catalog() []Group {
	plants := []Thing{}
	for _, plant := range Plants {
		plants = append(plants, plant.thing())
	}

	return []Group{{"House", Things}, {"More for the house", more}, {"Yard", yard}, {"Houseplants", plants}}
}

var more = []Thing{
	{Name: "Heat pump", Facts: []string{"Filter size"}, Upkeep: []Upkeep{
		{Name: "Change the heat pump filter", How: "Match the size printed on the old one's edge.", Every: 3, Unit: "months"},
		{Name: "Heat pump service", How: "Have it checked before the season it works hardest.", Every: 1, Unit: "years", Month: time.September},
	}},
	{Name: "Humidifier", Facts: []string{"Pad part number"}, Upkeep: []Upkeep{
		{Name: "Replace the humidifier pad", How: "Turn the water off first, and wipe out the scale while it's open.", Every: 1, Unit: "years", Month: time.October},
	}},
	{Name: "Dehumidifier", Facts: []string{"Drains to"}, Upkeep: []Upkeep{
		{Name: "Clean the dehumidifier filter", How: "Rinse it, let it dry, and empty the bucket.", Every: 1, Unit: "months", From: time.May, To: time.October},
	}},
	{Name: "Fire extinguisher", Facts: []string{"Replace by"}, Upkeep: []Upkeep{
		{Name: "Check the fire extinguisher", How: "The needle belongs in the green, with the pin and seal in place.", Every: 1, Unit: "months"},
	}},
	{Name: "Bathroom fan", Facts: []string{"Bulb type"}, Upkeep: []Upkeep{
		{Name: "Clean the bathroom fan", How: "Turn its power off, pull the cover down, and vacuum the dust.", Every: 6, Unit: "months"},
	}},
	{Name: "Generator", Facts: []string{"Oil type", "Fuel"}, Upkeep: []Upkeep{
		{Name: "Run the generator", How: "Outside and well away from doors and windows, with something plugged in, as its manual says.", Every: 1, Unit: "months"},
		{Name: "Change the generator oil", How: "Go by the manual if you've run it a lot.", Every: 1, Unit: "years"},
	}},
	{Name: "Radon system", Facts: []string{"Last reading"}, Upkeep: []Upkeep{
		{Name: "Check the radon fan gauge", How: "The two sides of the U-shaped tube should sit at different heights. Level means the fan has stopped.", Every: 1, Unit: "months"},
		{Name: "Retest for radon", How: "Use a test kit even with a working fan.", Every: 2, Unit: "years"},
	}},
	{Name: "Garbage disposal", Upkeep: []Upkeep{
		{Name: "Clean the disposal", How: "Grind ice, then run cold water. Never put a hand in it.", Every: 1, Unit: "months"},
	}},
}

var yard = []Thing{
	{Name: "Lawn", Facts: []string{"Grass type", "Area"}, Upkeep: []Upkeep{
		{Name: "Mow the lawn", How: "Take off no more than a third of the height.", Every: 1, Unit: "weeks", From: time.April, To: time.October},
		{Name: "Feed the lawn in fall", How: "For cool-season grass. Feed warm-season grass in early summer instead, and change the month.", Every: 1, Unit: "years", Month: time.September},
	}},
	{Name: "Lawn mower", Facts: []string{"Oil type", "Blade part number", "Spark plug"}, Upkeep: []Upkeep{
		{Name: "Get the mower ready", How: "Disconnect the spark plug or battery first. Then oil, air filter, and a sharp blade.", Every: 1, Unit: "years", Month: time.March},
	}},
	{Name: "Snow blower", Facts: []string{"Shear pin size", "Oil type"}, Upkeep: []Upkeep{
		{Name: "Get the snow blower ready", How: "Fresh fuel, oil, spare shear pins, and a test start before you need it.", Every: 1, Unit: "years", Month: time.October},
	}},
	{Name: "Deck", Facts: []string{"Stain color"}, Upkeep: []Upkeep{
		{Name: "Look over the deck", How: "Check where it joins the house, the railings, and the posts. Push a screwdriver into anything dark; soft wood is rotten.", Every: 1, Unit: "years", Month: time.April},
	}},
	{Name: "Pool", Facts: []string{"Gallons", "Filter type"}, Upkeep: []Upkeep{
		{Name: "Open the pool", How: "Cover off, equipment back on, then test and balance the water.", Every: 1, Unit: "years", Month: time.May},
		{Name: "Test the pool water", How: "Chlorine and pH at least. Follow the kit.", Every: 3, Unit: "days", From: time.May, To: time.September},
		{Name: "Close the pool", How: "Balance it, lower it, blow out the lines, and cover it.", Every: 1, Unit: "years", Month: time.September},
	}},
	{Name: "Vegetable garden", Upkeep: []Upkeep{
		{Name: "Get the garden bed ready", How: "Work in compost once the soil crumbles instead of clumping.", Every: 1, Unit: "years", Month: time.April},
		{Name: "Weed the garden", Every: 1, Unit: "weeks", From: time.May, To: time.September},
	}},
	{Name: "Grill", Facts: []string{"Igniter part"}, Upkeep: []Upkeep{
		{Name: "Clean and check the grill", How: "Clear the burners and brush soapy water on the gas hose. Bubbles mean a leak.", Every: 1, Unit: "years", Month: time.April},
	}},
}

// Plant is a houseplant, the light it likes, and how often to check whether it's thirsty.
type Plant struct {
	Name  string
	Light string
	Days  int64
	How   string
}

const (
	dryOut  = "Water only when the soil is dry all the way down. When in doubt, wait."
	dryTop  = "Push a finger in. If the top inch or two is dry, water until it drains."
	evenly  = "Keep the soil lightly damp, never soggy. Water when the surface feels dry."
	bright  = "Bright, out of direct sun"
	sunny   = "A sunny window"
	forgive = "Low to bright, out of direct sun"
)

// Plants are common houseplants. The days are between checks, because how fast a pot dries
// depends on the room and the season.
var Plants = []Plant{
	{"African violet", bright, 7, "Water from below when the surface feels dry, and keep the leaves dry."},
	{"Aloe vera", sunny, 21, dryOut},
	{"Bird of paradise", sunny, 7, dryTop},
	{"Boston fern", bright, 3, evenly},
	{"Cactus", sunny, 21, dryOut},
	{"Calathea", forgive, 5, evenly},
	{"Cast iron plant", forgive, 14, dryTop},
	{"Chinese evergreen", forgive, 10, dryTop},
	{"Christmas cactus", bright, 10, dryTop},
	{"Dracaena", forgive, 10, dryTop},
	{"English ivy", bright, 7, dryTop},
	{"Fiddle leaf fig", bright, 7, dryTop},
	{"Hoya", bright, 14, dryOut},
	{"Jade plant", sunny, 14, dryOut},
	{"Monstera", bright, 7, dryTop},
	{"Orchid (Phalaenopsis)", bright, 7, "When the roots look silvery, run water through the bark and let it all drain."},
	{"Palm", bright, 7, dryTop},
	{"Peace lily", forgive, 7, "It droops when it's thirsty. Water just before that, when the top inch is dry."},
	{"Peperomia", bright, 10, dryTop},
	{"Philodendron", forgive, 7, dryTop},
	{"Pilea", bright, 7, dryTop},
	{"Pothos", forgive, 10, dryTop},
	{"Rubber plant", bright, 10, dryTop},
	{"Snake plant", forgive, 21, dryOut},
	{"Spider plant", bright, 7, dryTop},
	{"Succulent", sunny, 14, dryOut},
	{"ZZ plant", forgive, 21, dryOut},
	{"Another houseplant", bright, 7, dryTop},
}

func (p Plant) thing() Thing {
	return Thing{Name: p.Name, Facts: []string{"Light: " + p.Light, "Pot size"}, Upkeep: []Upkeep{
		{Name: "Check if {it} needs water", How: p.How, Every: p.Days, Unit: "days"},
		{Name: "Feed {it}", How: "Houseplant food at half strength, on damp soil.", Every: 2, Unit: "months", First: 30, From: time.March, To: time.September},
	}}
}
