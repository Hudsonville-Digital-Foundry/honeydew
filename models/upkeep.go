package models

import (
	"time"

	"go.laravel.com/date"
)

// Upkeep is care that comes round again: a filter every three months, gutters each November.
type Upkeep struct {
	ID      int64   `json:"id"`
	HouseID int64   `json:"-"`
	ThingID *int64  `json:"thing_id"`
	PlaceID *int64  `json:"place_id"`
	Name    string  `json:"name"`
	How     *string `json:"how"`
	Every   int64   `json:"every"`
	Unit    string  `json:"unit"`
	Month   *int64  `json:"month"`
	// FromMonth and ToMonth keep upkeep to a season, such as mowing from April to October. The
	// season may run through the new year.
	FromMonth  *int64     `json:"from_month"`
	ToMonth    *int64     `json:"to_month"`
	DueOn      date.Date  `json:"due_on"`
	LastDoneOn *date.Date `json:"last_done_on"`
	CreatedAt  time.Time  `json:"-"`
	UpdatedAt  time.Time  `json:"-"`

	Thing *Thing `json:"thing,omitzero" model:"belongs_to"`
	Place *Place `json:"place,omitzero" model:"belongs_to"`
}

// Units are the steps an upkeep repeats in.
var Units = []string{"days", "weeks", "months", "years"}

// NextAfter is when the upkeep is due again once it's done on a date. Upkeep tied to a month
// returns to that month: gutters due in November and cleaned in late October wait for the next
// November, and so do gutters that weren't cleaned until January.
func (u *Upkeep) NextAfter(done date.Date) date.Date {
	if u.Month != nil {
		years := max(int(u.Every), 1)
		next := date.Date{Year: done.Year, Month: time.Month(*u.Month), Day: 1}
		for next.Before(done.AddMonths(6)) {
			next = next.AddYears(1)
		}

		return next.AddYears(years - 1)
	}

	every := int(u.Every)
	switch u.Unit {
	case "days":
		return u.InSeason(done.AddDays(every))
	case "weeks":
		return u.InSeason(done.AddDays(7 * every))
	case "years":
		return u.InSeason(done.AddYears(every))
	default:
		return u.InSeason(done.AddMonths(every))
	}
}

// InSeason is the date itself when it's in season, or the first day of the next season.
func (u *Upkeep) InSeason(on date.Date) date.Date {
	if u.FromMonth == nil || u.ToMonth == nil {
		return on
	}

	from, to, month := *u.FromMonth, *u.ToMonth, int64(on.Month)
	inside := from <= month && month <= to
	if from > to {
		inside = month >= from || month <= to
	}
	if inside {
		return on
	}

	next := date.Date{Year: on.Year, Month: time.Month(from), Day: 1}
	if next.Before(on) {
		next = next.AddYears(1)
	}

	return next
}

// WhereAt is the upkeep's place: its own, or the place of the thing it's for.
func (u *Upkeep) WhereAt() *int64 {
	if u.PlaceID == nil && u.Thing != nil {
		return u.Thing.PlaceID
	}

	return u.PlaceID
}
