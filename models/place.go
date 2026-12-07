package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Floors a place can be on, from the roof down. The house drawing stacks them in this order.
var Floors = []string{"attic", "third", "second", "main", "basement", "outside"}

// Fact is one thing worth looking up later, such as "Filter size: 16x25x4" or "Wall color".
type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Place is a room or an area outside.
type Place struct {
	ID        int64           `json:"id"`
	HouseID   int64           `json:"-"`
	Name      string          `json:"name"`
	Floor     string          `json:"floor"`
	Position  int64           `json:"position"`
	Facts     db.JSON[[]Fact] `json:"facts"`
	Notes     *string         `json:"notes"`
	CreatedAt time.Time       `json:"-"`
	UpdatedAt time.Time       `json:"-"`
}

// Places are the current house's places, from the roof down.
func Places(ctx context.Context) ([]Place, error) {
	return Mine[Place](ctx).
		InOrderOf("floor", "attic", "third", "second", "main", "basement", "outside").
		OrderBy("position").OrderBy("id").Get(ctx)
}

// Thing is anything in or on the house worth keeping a record of: a furnace, a faucet, a roof.
type Thing struct {
	ID            int64           `json:"id"`
	HouseID       int64           `json:"-"`
	PlaceID       *int64          `json:"place_id"`
	Name          string          `json:"name"`
	Maker         *string         `json:"maker"`
	Model         *string         `json:"model"`
	Serial        *string         `json:"serial"`
	InstalledOn   *date.Date      `json:"installed_on"`
	WarrantyUntil *date.Date      `json:"warranty_until"`
	RetiredOn     *date.Date      `json:"retired_on"`
	Facts         db.JSON[[]Fact] `json:"facts"`
	Notes         *string         `json:"notes"`
	CreatedAt     time.Time       `json:"-"`
	UpdatedAt     time.Time       `json:"-"`

	Place *Place `json:"place,omitzero" model:"belongs_to"`
}

// Person is someone the house calls: a plumber, the lawn service, a neighbor with a key.
type Person struct {
	ID        int64     `json:"id"`
	HouseID   int64     `json:"-"`
	Name      string    `json:"name"`
	Trade     *string   `json:"trade"`
	Company   *string   `json:"company"`
	Phone     *string   `json:"phone"`
	Email     *string   `json:"email"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// CleanFacts drops blank rows. A label without a value stays, as a blank to fill in later.
func CleanFacts(facts []Fact) []Fact {
	kept := []Fact{}
	for _, fact := range facts {
		fact.Label, fact.Value = strings.TrimSpace(fact.Label), strings.TrimSpace(fact.Value)
		if fact.Label != "" || fact.Value != "" {
			kept = append(kept, fact)
		}
	}

	return kept
}
