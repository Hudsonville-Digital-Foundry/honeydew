package models

import (
	"math"
	"time"

	"go.laravel.com/db"
)

// PlanKinds are what a plan is drawn from. Lines are dashed, for a ceiling slope or a pipe.
var PlanKinds = []string{"wall", "door", "window", "box", "line", "note"}

// PlanItem is one mark on a plan, in inches. Walls and lines run from X,Y to X2,Y2. Everything
// else is centered on X,Y, is W wide and H deep, and is turned by Angle degrees.
type PlanItem struct {
	ID    string  `json:"id"`
	Kind  string  `json:"kind"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	X2    float64 `json:"x2"`
	Y2    float64 `json:"y2"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Angle float64 `json:"angle"`
	Label string  `json:"label"`
}

// Plan is a drawing of a room to scale, for working out what fits before building it.
type Plan struct {
	ID      int64               `json:"id"`
	HouseID int64               `json:"-"`
	PlaceID *int64              `json:"place_id"`
	JobID   *int64              `json:"job_id"`
	Name    string              `json:"name"`
	Items   db.JSON[[]PlanItem] `json:"items"`
	// Backdrop is a picture to trace over, such as a floor plan a scanning app exported.
	// BackdropWidth is how wide it is in real inches.
	BackdropID    *int64  `json:"backdrop_id"`
	BackdropWidth float64 `json:"backdrop_width"`
	// Version counts saves, so two people drawing at once don't erase each other's work.
	Version   int64     `json:"version"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"updated_at"`

	Place *Place `json:"place,omitzero" model:"belongs_to"`
	Job   *Job   `json:"job,omitzero" model:"belongs_to"`
}

// ProblemWith says what's wrong with a drawing, or "".
func ProblemWith(items []PlanItem) string {
	if len(items) > 1000 {
		return "A plan can hold 1,000 items."
	}

	ids := map[string]bool{}
	for _, item := range items {
		known := false
		for _, kind := range PlanKinds {
			known = known || kind == item.Kind
		}
		if !known {
			return "A plan item is a wall, door, window, box, line or note."
		}
		if item.ID == "" || len(item.ID) > 40 || ids[item.ID] {
			return "Every plan item needs an ID of its own."
		}
		ids[item.ID] = true
		if len(item.Label) > 300 {
			return "A label can be 300 characters."
		}
		for _, inches := range []float64{item.X, item.Y, item.X2, item.Y2, item.W, item.H, item.Angle} {
			if math.Abs(inches) > 12000 {
				return "A plan can be 1,000 feet across."
			}
		}
		if item.W < 0 || item.H < 0 {
			return "Sizes can't be negative."
		}
	}

	return ""
}

// RectangleRoom is four walls around a room's inside measurements, in inches.
func RectangleRoom(width, length float64) []PlanItem {
	return []PlanItem{
		{ID: "north", Kind: "wall", X: 0, Y: 0, X2: width, Y2: 0},
		{ID: "east", Kind: "wall", X: width, Y: 0, X2: width, Y2: length},
		{ID: "south", Kind: "wall", X: width, Y: length, X2: 0, Y2: length},
		{ID: "west", Kind: "wall", X: 0, Y: length, X2: 0, Y2: 0},
	}
}
