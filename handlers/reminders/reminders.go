// Package reminders is how a member hears from the house.
package reminders

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/models"
	"honeydew/notify"
)

type Form struct {
	Remind        string `json:"remind"`
	RemindByEmail bool   `json:"remind_by_email"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Remind, rule.Required, rule.In(models.Reminders...)))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, models.CurrentUser(r), db.Values{"remind": form.Remind, "remind_by_email": form.RemindByEmail})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved")

	return web.Back()
}

// Phone is a browser's push subscription.
type Phone struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

func (f *Phone) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Endpoint, rule.Required, rule.Max(2000)),
		rule.Field(&f.P256dh, rule.Required, rule.Max(200)),
		rule.Field(&f.Auth, rule.Required, rule.Max(100)),
	)
}

// Store turns on notifications for the phone or browser the member is using, and sends one to
// show that it works.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Phone]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(form.Endpoint, "https://") {
		return web.Invalid("endpoint", "This browser can't receive notifications.")
	}

	// The phone may have belonged to another member before...
	if _, err := model.Query[models.PushSubscription]().WhereEq("endpoint", form.Endpoint).Delete(r); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	phone := models.PushSubscription{UserID: user.ID, Endpoint: form.Endpoint, P256dh: form.P256dh, Auth: form.Auth}
	if err := model.Create(r, &phone); err != nil {
		return web.Fail(err)
	}
	if err := notify.Send(r, user, notify.Message{Title: "Notifications are on", Body: "This is where the house will find you.", Path: "/"}); err != nil {
		r.Report(err)
		return web.Invalid("endpoint", "The test notification didn't go out. The server log says why.")
	}

	return web.Back()
}

// Destroy turns off notifications on all the member's phones.
func Destroy(r *web.Request) *web.Response {
	if _, err := model.Query[models.PushSubscription]().WhereEq("user_id", models.CurrentUser(r).ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
