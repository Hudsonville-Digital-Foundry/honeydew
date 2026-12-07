package models

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Stages a job moves through.
const (
	StageTodo    = "todo"
	StageWaiting = "waiting"
	StageDoing   = "doing"
	StageDone    = "done"
)

// Job is work with an end: fix the faucet, finish the attic. A big one has steps and a budget.
type Job struct {
	ID          int64             `json:"id"`
	HouseID     int64             `json:"-"`
	ThingID     *int64            `json:"thing_id"`
	PlaceID     *int64            `json:"place_id"`
	PersonID    *int64            `json:"person_id"`
	UserID      *int64            `json:"user_id"`
	Name        string            `json:"name"`
	Notes       *string           `json:"notes"`
	Stage       string            `json:"stage"`
	WaitingOn   *string           `json:"waiting_on"`
	DueOn       *date.Date        `json:"due_on"`
	FinishedOn  *date.Date        `json:"finished_on"`
	BudgetCents *int64            `json:"budget_cents"`
	Tags        db.JSON[[]string] `json:"tags"`
	CreatedAt   time.Time         `json:"-"`
	UpdatedAt   time.Time         `json:"-"`

	Thing  *Thing    `json:"thing,omitzero" model:"belongs_to"`
	Place  *Place    `json:"place,omitzero" model:"belongs_to"`
	Person *Person   `json:"person,omitzero" model:"belongs_to"`
	User   *User     `json:"user,omitzero" model:"belongs_to"`
	Steps  []JobStep `json:"steps,omitzero" model:"has_many"`
}

// CleanTags trims tags and drops blanks and repeats.
func CleanTags(tags []string) []string {
	kept := []string{}
	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag != "" && !slices.Contains(kept, tag) {
			kept = append(kept, tag)
		}
	}

	return kept
}

// TableName keeps clear of the queue's own jobs table.
func (Job) TableName() string { return "house_jobs" }

// WhereAt is the job's place: its own, or the place of the thing it's for.
func (j *Job) WhereAt() *int64 {
	if j.PlaceID == nil && j.Thing != nil {
		return j.Thing.PlaceID
	}

	return j.PlaceID
}

type JobStep struct {
	ID        int64     `json:"id"`
	JobID     int64     `json:"job_id"`
	Name      string    `json:"name"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}
