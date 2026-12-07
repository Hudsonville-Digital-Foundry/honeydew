// Package home is the house itself: every floor and room, with a light on where something's due.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"honeydew/models"
)

type room struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Floor string `json:"floor"`
	// Due is how many things there need doing today. Any at all turns the light on.
	Due int `json:"due"`
}

func Show(r *web.Request) *web.Response {
	today := models.Today(r)

	places, err := models.Places(r)
	if err != nil {
		return web.Fail(err)
	}
	upkeep, err := models.Mine[models.Upkeep](r).With("thing", "place").
		WhereLe("due_on", today.AddDays(14)).OrderBy("due_on").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := models.Mine[models.Job](r).With("thing", "place").
		WhereNe("stage", models.StageDone).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := models.Mine[models.Entry](r).With("thing", "place", "person", "papers").
		OrderByDesc("happened_on").OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	due := map[int64]int{}
	for _, item := range upkeep {
		if at := item.WhereAt(); at != nil && !item.DueOn.After(today) {
			due[*at]++
		}
	}
	for _, job := range jobs {
		if at := job.WhereAt(); at != nil && job.DueOn != nil && !job.DueOn.After(today) {
			due[*at]++
		}
	}

	rooms := []room{}
	for _, place := range places {
		rooms = append(rooms, room{ID: place.ID, Name: place.Name, Floor: place.Floor, Due: due[place.ID]})
	}

	return inertia.Render("Home", inertia.Props{
		"rooms": rooms, "upkeep": upkeep, "jobs": jobs, "entries": entries,
	})
}
