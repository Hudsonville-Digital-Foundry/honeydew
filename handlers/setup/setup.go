// Package setup claims a fresh install: the first account becomes the owner.
package setup

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

const codeKey = "setup:code"

type Owner struct {
	Code     string `json:"code" transform:"lowercase"`
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Owner) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

// Needed reports whether this is a fresh install with no accounts.
func Needed(ctx context.Context) (bool, error) {
	exists, err := model.Query[models.User]().Exists(ctx)

	return !exists, err
}

// Create shows the setup form. The code goes to the server log, so only someone who can read the
// log can claim an install on a public address.
func Create(r *web.Request) *web.Response {
	needed, err := Needed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !needed {
		return web.RedirectRoute("login")
	}

	code, err := cache.Remember(r, codeKey, 24*time.Hour, func(context.Context) (string, error) {
		return strings.ToLower(str.Random(16)), nil
	})
	if err != nil {
		return web.Fail(err)
	}
	slog.WarnContext(r, "Honeydew has no accounts yet. Your setup code is "+code)

	return inertia.Render("Auth/Setup")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Owner]()
	if err != nil {
		return web.Fail(err)
	}

	needed, err := Needed(r)
	if err != nil {
		return web.Fail(err)
	}
	if !needed {
		return web.RedirectRoute("login")
	}

	code, found, err := cache.Get[string](r, codeKey)
	if err != nil {
		return web.Fail(err)
	}
	if !found || subtle.ConstantTimeCompare([]byte(code), []byte(form.Code)) != 1 {
		return web.Invalid("code", "That isn't the setup code in the server log.")
	}

	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	owner := models.User{Name: form.Name, Email: form.Email, Password: password, Owner: true, Remind: "daily"}
	if err := model.Create(r, &owner); err != nil {
		return web.Fail(err)
	}
	if err := cache.Forget(r, codeKey); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &owner, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("houses.create")
}
