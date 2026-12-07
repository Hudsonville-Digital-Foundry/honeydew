// Package passwords resets a forgotten password by email, on installs that can send email.
package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
	"honeydew/notify"
)

type Forgot struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Forgot) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type Reset struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Reset) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Auth/Forgot", inertia.Props{"can_email": notify.CanEmail(r)})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Forgot]()
	if err != nil {
		return web.Fail(err)
	}
	// Without a mail server the link would only land in the log...
	if notify.CanEmail(r) {
		if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "sent", true)

	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Auth/Reset", inertia.Props{"token": r.PathValue("token"), "email": r.URL.Query().Get("email")})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Reset]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}
