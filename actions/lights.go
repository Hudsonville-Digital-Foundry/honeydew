package actions

import (
	"context"

	"go.laravel.com/date"

	"honeydew/models"
)

// Room is a place and how many things there need doing today. Any at all turns its light on.
type Room struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Floor string `json:"floor"`
	Due   int    `json:"due"`
}

// Needs is what the current house needs: upkeep due within some days, every open job, and
// warranties about to end.
type Needs struct {
	Rooms      []Room          `json:"rooms"`
	Upkeep     []models.Upkeep `json:"upkeep"`
	Jobs       []models.Job    `json:"jobs"`
	Warranties []models.Thing  `json:"warranties"`
}

func Need(ctx context.Context, days int) (Needs, error) {
	today := models.Today(ctx)
	needs := Needs{Rooms: []Room{}}

	places, err := models.Places(ctx)
	if err != nil {
		return needs, err
	}
	needs.Upkeep, err = models.Mine[models.Upkeep](ctx).With("thing", "place").
		WhereLe("due_on", today.AddDays(days)).OrderBy("due_on").OrderBy("id").Get(ctx)
	if err != nil {
		return needs, err
	}
	needs.Jobs, err = models.Mine[models.Job](ctx).With("thing", "place", "user", "steps").
		WhereNe("stage", models.StageDone).OrderBy("id").Get(ctx)
	if err != nil {
		return needs, err
	}
	// A month is time enough to get something looked at while it's still covered...
	needs.Warranties, err = models.Mine[models.Thing](ctx).WhereNull("retired_on").
		WhereGe("warranty_until", today).WhereLe("warranty_until", today.AddDays(30)).OrderBy("warranty_until").Get(ctx)
	if err != nil {
		return needs, err
	}

	due := map[int64]int{}
	for _, item := range needs.Upkeep {
		if at := item.WhereAt(); at != nil && !item.DueOn.After(today) {
			due[*at]++
		}
	}
	for _, job := range needs.Jobs {
		if at := job.WhereAt(); at != nil && job.DueOn != nil && !job.DueOn.After(today) {
			due[*at]++
		}
	}
	for _, place := range places {
		needs.Rooms = append(needs.Rooms, Room{ID: place.ID, Name: place.Name, Floor: place.Floor, Due: due[place.ID]})
	}

	return needs, nil
}

// Between names what comes due after one date, up to and including another. A nil after starts at
// the beginning.
func (n Needs) Between(after *date.Date, until date.Date) []string {
	within := func(on date.Date) bool { return !on.After(until) && (after == nil || on.After(*after)) }

	names := []string{}
	for _, item := range n.Upkeep {
		if within(item.DueOn) {
			names = append(names, item.Name)
		}
	}
	for _, job := range n.Jobs {
		if job.DueOn != nil && within(*job.DueOn) {
			names = append(names, job.Name)
		}
	}

	return names
}
