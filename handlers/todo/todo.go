// Package todo is everything the house needs: jobs by stage, and all its upkeep.
package todo

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"honeydew/models"
)

func Index(r *web.Request) *web.Response {
	upkeep, err := models.Mine[models.Upkeep](r).With("thing", "place").OrderBy("due_on").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	jobs, err := models.Mine[models.Job](r).With("thing", "place", "user", "steps").
		WhereNe("stage", models.StageDone).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Todo", inertia.Props{"upkeep": upkeep, "jobs": jobs})
}
