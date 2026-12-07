// Package home is the house itself: every floor and room, with a light on where something's due.
package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"honeydew/actions"
	"honeydew/models"
)

func Show(r *web.Request) *web.Response {
	needs, err := actions.Need(r, 14)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := models.Mine[models.Entry](r).With("thing", "place", "person", "papers").
		OrderByDesc("happened_on").OrderByDesc("id").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"rooms": needs.Rooms, "upkeep": needs.Upkeep, "jobs": needs.Jobs, "warranties": needs.Warranties, "entries": entries,
	})
}
