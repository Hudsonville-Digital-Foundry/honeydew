package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Guest is a link to part of the house for someone without an account: a tenant, a house sitter,
// a buyer. It shows the chosen rooms' facts and manuals, and never costs, notes or serial numbers.
type Guest struct {
	ID         int64            `json:"id"`
	HouseID    int64            `json:"-"`
	Name       string           `json:"name"`
	Token      string           `json:"-"`
	Welcome    *string          `json:"welcome"`
	PlaceIDs   db.JSON[[]int64] `json:"place_ids" db:"place_ids"`
	PersonIDs  db.JSON[[]int64] `json:"person_ids" db:"person_ids"`
	WholeHouse bool             `json:"whole_house"`
	History    bool             `json:"history"`
	CanReport  bool             `json:"can_report"`
	ExpiresOn  *date.Date       `json:"expires_on"`
	SeenAt     *time.Time       `json:"seen_at"`
	CreatedAt  time.Time        `json:"-"`
	UpdatedAt  time.Time        `json:"-"`
}

// Sees reports whether something in the place is the guest's to see. Things in no room go with
// the whole house.
func (g *Guest) Sees(placeID *int64) bool {
	if placeID == nil {
		return g.WholeHouse
	}
	for _, id := range g.PlaceIDs.V {
		if id == *placeID {
			return true
		}
	}

	return false
}
