// Package invitations lets someone join the household with a link the owner passes on. There's no
// email involved, so it works on an install that can't send any.
package invitations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
)

type NewInvitation struct {
	Name string `json:"name"`
}

func (f *NewInvitation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

type Accept struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Accept) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(10), hash.Password),
	)
}

func Store(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Owner {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[NewInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	token := str.Random(48)
	invitation := models.Invitation{Name: form.Name, TokenHash: hashed(token), ExpiresAt: date.Now(r).Add(7 * 24 * time.Hour)}
	if err := model.Create(r, &invitation); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "invitation_url", urls.To(r, "/join/"+token))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Owner {
		return web.Abort(http.StatusForbidden)
	}
	invitation, err := model.FromRoute[models.Invitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	invitation, err := open(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/Join", inertia.Props{"name": invitation.Name, "token": r.PathValue("token")})
}

func Update(r *web.Request) *web.Response {
	invitation, err := open(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Accept]()
	if err != nil {
		return web.Fail(err)
	}
	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: password, Remind: "daily"}
	err = db.Transaction(r, func(ctx context.Context) error {
		// The row count makes the link work once even if it's submitted twice at the same time...
		deleted, err := model.Query[models.Invitation]().WhereEq("id", invitation.ID).Delete(ctx)
		if err != nil {
			return err
		}
		if deleted == 0 {
			return &db.NotFoundError{}
		}

		return model.Create(ctx, &user)
	})
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func open(r *web.Request) (models.Invitation, error) {
	return model.Query[models.Invitation]().WhereEq("token_hash", hashed(r.PathValue("token"))).WhereFuture("expires_at").First(r)
}

func hashed(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}
