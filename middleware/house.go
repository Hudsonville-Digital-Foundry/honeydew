// Package middleware resolves which house a request is about.
package middleware

import (
	"go.laravel.com/web"

	"honeydew/models"
)

// House puts the house the signed-in member is looking at on the request.
type House struct{}

func (House) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return next(r)
	}

	house, err := models.HouseFor(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if house == nil {
		return next(r)
	}

	return next(r.WithContext(models.WithHouse(r.Context(), house)))
}

// RequireHouse sends a member with no house yet to add the first one.
type RequireHouse struct{}

func (RequireHouse) Handle(r *web.Request, next web.Next) *web.Response {
	if models.CurrentHouse(r) == nil {
		return web.RedirectRoute("houses.create")
	}

	return next(r)
}
