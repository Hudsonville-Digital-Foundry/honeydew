package members

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type ChangePassword struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

func (f *ChangePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

// Update changes the signed-in member's own password.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ChangePassword]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	matched, err := auth.Validate[models.User](r, user.Email, form.Current)
	if err != nil {
		return web.Fail(err)
	}
	if matched == nil {
		return web.Invalid("current", "That isn't your current password.")
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"password": password}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Password changed")

	return web.Back()
}

// Destroy removes a member. What they recorded stays, under their name.
func Destroy(r *web.Request) *web.Response {
	member, err := model.FromRoute[models.User](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if !models.CurrentUser(r).Owner || member.Owner {
		return web.Abort(http.StatusForbidden)
	}
	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
