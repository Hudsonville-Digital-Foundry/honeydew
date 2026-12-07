// Package currenthouses switches which house a member is looking at.
package currenthouses

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"honeydew/models"
)

func Store(r *web.Request) *web.Response {
	house, err := model.FromRoute[models.House](r, "house")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"house_id": house.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
