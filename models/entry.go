package models

import (
	"time"

	"go.laravel.com/date"
)

// Kinds of entry.
const (
	EntryNote   = "note"
	EntryUpkeep = "upkeep"
	EntryJob    = "job"
	EntryCost   = "cost"
)

// Entry is something that happened to the house. Together they're its history.
type Entry struct {
	ID         int64     `json:"id"`
	HouseID    int64     `json:"-"`
	Kind       string    `json:"kind"`
	HappenedOn date.Date `json:"happened_on"`
	Title      string    `json:"title"`
	Body       *string   `json:"body"`
	CostCents  *int64    `json:"cost_cents"`
	ThingID    *int64    `json:"thing_id"`
	PlaceID    *int64    `json:"place_id"`
	JobID      *int64    `json:"job_id"`
	UpkeepID   *int64    `json:"upkeep_id"`
	PersonID   *int64    `json:"person_id"`
	// WasDueOn is when the upkeep was due before this, so deleting the entry can put it back.
	WasDueOn *date.Date `json:"was_due_on"`
	// RecordedBy is a name rather than an account, so it survives the member leaving and the
	// house changing hands.
	RecordedBy *string   `json:"recorded_by"`
	CreatedAt  time.Time `json:"-"`
	UpdatedAt  time.Time `json:"-"`

	Thing  *Thing  `json:"thing,omitzero" model:"belongs_to"`
	Place  *Place  `json:"place,omitzero" model:"belongs_to"`
	Person *Person `json:"person,omitzero" model:"belongs_to"`
	Papers []Paper `json:"papers,omitzero" model:"has_many"`
}

// PapersDisk holds uploaded files. Nothing on it is public; the papers handler serves them.
const PapersDisk = "papers"

// PaperKinds are what a paper can be.
var PaperKinds = []string{"manual", "warranty", "receipt", "photo", "permit", "inspection", "other"}

// Paper is a kept file: a manual, a receipt, a photo of what's behind the drywall.
type Paper struct {
	ID        int64     `json:"id"`
	HouseID   int64     `json:"-"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Path      string    `json:"-"`
	Mime      string    `json:"mime"`
	Size      int64     `json:"size"`
	ThingID   *int64    `json:"thing_id"`
	PlaceID   *int64    `json:"place_id"`
	JobID     *int64    `json:"job_id"`
	EntryID   *int64    `json:"entry_id"`
	PersonID  *int64    `json:"person_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`

	Thing *Thing `json:"thing,omitzero" model:"belongs_to"`
	Place *Place `json:"place,omitzero" model:"belongs_to"`
}
