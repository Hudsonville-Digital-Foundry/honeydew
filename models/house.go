package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// House is what everything in Honeydew belongs to, so the whole record can move with it.
type House struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Address       *string    `json:"address"`
	YearBuilt     *int64     `json:"year_built"`
	MovedInOn     *date.Date `json:"moved_in_on"`
	Timezone      string     `json:"timezone"`
	CalendarToken string     `json:"-"`
	CreatedAt     time.Time  `json:"-"`
	UpdatedAt     time.Time  `json:"-"`
}

// Today is the date at the house, so an evening chore isn't overdue because UTC has moved on.
func (h *House) Today(ctx context.Context) date.Date {
	location, err := time.LoadLocation(h.Timezone)
	if err != nil {
		location = time.UTC
	}

	return date.TodayIn(ctx, location)
}

type houseKey struct{}

func WithHouse(ctx context.Context, house *House) context.Context {
	return context.WithValue(ctx, houseKey{}, house)
}

func CurrentHouse(ctx context.Context) *House {
	house, _ := ctx.Value(houseKey{}).(*House)

	return house
}

// Today is the date at the current house.
func Today(ctx context.Context) date.Date {
	return CurrentHouse(ctx).Today(ctx)
}

// HouseFor is the house the member last picked, or the first one, or nil when there are none.
func HouseFor(ctx context.Context, user *User) (*House, error) {
	if user.HouseID != nil {
		house, err := model.Find[House](ctx, *user.HouseID)
		if err == nil {
			return &house, nil
		}
		if !db.IsNotFound(err) {
			return nil, err
		}
	}

	houses, err := model.Query[House]().OrderBy("id").Limit(1).Get(ctx)
	if err != nil || len(houses) == 0 {
		return nil, err
	}

	return &houses[0], nil
}

// Mine starts a query for the current house's records. Every lookup of a house's records goes
// through it, so a record of another house is a 404.
func Mine[T any](ctx context.Context) *model.Builder[T] {
	return model.Query[T]().WhereEq("house_id", CurrentHouse(ctx).ID)
}

// Links are the records another record is about. Each is optional.
type Links struct {
	PlaceID  *int64
	ThingID  *int64
	JobID    *int64
	PersonID *int64
	EntryID  *int64
	PaperID  *int64
}

// Check returns the form field that points at a record outside the current house, or "".
func (l Links) Check(ctx context.Context) (string, error) {
	checks := []struct {
		field  string
		id     *int64
		exists func(int64) (bool, error)
	}{
		{"place_id", l.PlaceID, func(id int64) (bool, error) { return Mine[Place](ctx).WhereEq("id", id).Exists(ctx) }},
		{"thing_id", l.ThingID, func(id int64) (bool, error) { return Mine[Thing](ctx).WhereEq("id", id).Exists(ctx) }},
		{"job_id", l.JobID, func(id int64) (bool, error) { return Mine[Job](ctx).WhereEq("id", id).Exists(ctx) }},
		{"person_id", l.PersonID, func(id int64) (bool, error) { return Mine[Person](ctx).WhereEq("id", id).Exists(ctx) }},
		{"entry_id", l.EntryID, func(id int64) (bool, error) { return Mine[Entry](ctx).WhereEq("id", id).Exists(ctx) }},
		{"paper_id", l.PaperID, func(id int64) (bool, error) { return Mine[Paper](ctx).WhereEq("id", id).Exists(ctx) }},
	}

	for _, check := range checks {
		if check.id == nil {
			continue
		}
		exists, err := check.exists(*check.id)
		if err != nil {
			return "", err
		}
		if !exists {
			return check.field, nil
		}
	}

	return "", nil
}
