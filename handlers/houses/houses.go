// Package houses adds, switches, and changes houses.
package houses

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"honeydew/mcp"
	"honeydew/models"
	"honeydew/notify"
	"honeydew/starter"
)

type Details struct {
	Name      string     `json:"name"`
	Address   *string    `json:"address"`
	YearBuilt *int64     `json:"year_built"`
	MovedInOn *date.Date `json:"moved_in_on"`
	Timezone  string     `json:"timezone"`
}

func (f *Details) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.YearBuilt, rule.Between(1500, 2200)),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
	)
}

type NewHouse struct {
	Details
	Rooms  []string `json:"rooms"`
	Things []string `json:"things"`
}

func (f *NewHouse) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.YearBuilt, rule.Between(1500, 2200)),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
		rule.Field(&f.Rooms, rule.Max(100)),
		rule.Field(&f.Things, rule.Max(100)),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Houses/Create", inertia.Props{"rooms": starter.Rooms, "things": starter.Things})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewHouse]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		house := models.House{
			Name: form.Name, Address: form.Address, YearBuilt: form.YearBuilt, MovedInOn: form.MovedInOn,
			Timezone: form.Timezone, CalendarToken: str.Random(40),
		}
		if err := model.Create(ctx, &house); err != nil {
			return err
		}
		if err := model.Update(ctx, models.CurrentUser(r), db.Values{"house_id": house.ID}); err != nil {
			return err
		}

		return starter.Fill(models.WithHouse(ctx, &house), form.Rooms, form.Things)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

// Edit is the settings page.
func Edit(r *web.Request) *web.Response {
	members, err := model.Query[models.User]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	invitations, err := model.Query[models.Invitation]().WhereFuture("expires_at").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	key, err := notify.Key(r)
	if err != nil {
		return web.Fail(err)
	}
	phones, err := model.Query[models.PushSubscription]().WhereEq("user_id", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	connections, err := mcp.Connections(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings", inertia.Props{
		"connections": connections, "mcp_url": urls.To(r, "/mcp"),
		"reminders": map[string]any{
			"remind": user.Remind, "remind_by_email": user.RemindByEmail, "can_email": notify.CanEmail(r),
			"push_key": key.Public, "phones": phones,
		},
		"status_url":   urls.To(r, "/calendar/"+models.CurrentHouse(r).CalendarToken+"/status.json"),
		"members":      members,
		"invitations":  invitations,
		"calendar_url": urls.To(r, "/calendar/"+models.CurrentHouse(r).CalendarToken+"/house.ics"),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Details]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, models.CurrentHouse(r), db.Values{
		"name": form.Name, "address": form.Address, "year_built": form.YearBuilt,
		"moved_in_on": form.MovedInOn, "timezone": form.Timezone,
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Saved")

	return web.Back()
}

// Destroy deletes the house and everything in its record, for after it's been handed over.
func Destroy(r *web.Request) *web.Response {
	if !models.CurrentUser(r).Owner {
		return web.Abort(http.StatusForbidden)
	}

	papers, err := models.Mine[models.Paper](r).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, models.CurrentHouse(r)); err != nil {
		return web.Fail(err)
	}
	for _, paper := range papers {
		if err := storage.Use(models.PapersDisk).Delete(r, paper.Path); err != nil {
			r.Report(err)
		}
	}

	return web.RedirectRoute("home")
}
