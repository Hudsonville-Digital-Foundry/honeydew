// Package notify tells members about the house, on their phones and by email.
package notify

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"honeydew/actions"
	"honeydew/models"
)

// Message is one notification. Path is the page it opens.
type Message struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Path  string `json:"path"`
}

// CanEmail reports whether this install is set up to send email.
func CanEmail(ctx context.Context) bool {
	return config.From(ctx).Mail.Mailer != "log"
}

// Key is the key that identifies this Honeydew to push services.
func Key(ctx context.Context) (models.PushKey, error) {
	key, err := model.Query[models.PushKey]().OrderBy("id").First(ctx)
	if !db.IsNotFound(err) {
		return key, err
	}
	if key.Private, key.Public, err = webpush.GenerateVAPIDKeys(); err != nil {
		return key, err
	}
	if err := model.Create(ctx, &key); err != nil {
		return key, err
	}

	// Two first visits at once both make one, and the older one wins...
	return model.Query[models.PushKey]().OrderBy("id").First(ctx)
}

// Send tells a member, wherever they've asked to hear from the house. A phone that can't be
// reached doesn't stop the rest.
func Send(ctx context.Context, user *models.User, message Message) error {
	errs := []error{push(ctx, user, message)}
	if user.RemindByEmail && CanEmail(ctx) {
		link := strings.TrimSuffix(config.From(ctx).App.URL, "/") + message.Path
		errs = append(errs, mail.To(user).Send(ctx, mail.Message{
			Subject: message.Title, Text: message.Body + "\n\n" + link + "\n",
		}))
	}

	return errors.Join(errs...)
}

// Everyone tells every member who hasn't turned reminders off.
func Everyone(ctx context.Context, message Message) error {
	members, err := model.Query[models.User]().WhereNe("remind", "never").Get(ctx)
	if err != nil {
		return err
	}
	errs := []error{}
	for _, member := range members {
		errs = append(errs, Send(ctx, &member, message))
	}

	return errors.Join(errs...)
}

func push(ctx context.Context, user *models.User, message Message) error {
	phones, err := model.Query[models.PushSubscription]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil || len(phones) == 0 {
		return err
	}
	key, err := Key(ctx)
	if err != nil {
		return err
	}
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}

	errs := []error{}
	for _, phone := range phones {
		response, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
			Endpoint: phone.Endpoint, Keys: webpush.Keys{P256dh: phone.P256dh, Auth: phone.Auth},
		}, &webpush.Options{
			HTTPClient: &http.Client{Timeout: 10 * time.Second}, TTL: 24 * 60 * 60,
			Subscriber: config.From(ctx).App.URL, VAPIDPublicKey: key.Public, VAPIDPrivateKey: key.Private,
		})
		if err != nil {
			errs = append(errs, err)
			continue
		}
		errs = append(errs, response.Body.Close())

		switch {
		case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone:
			errs = append(errs, model.Delete(ctx, &phone)) // They turned notifications off...
		case response.StatusCode >= 400:
			errs = append(errs, fmt.Errorf("notify: a push service answered %s", response.Status))
		}
	}

	return errors.Join(errs...)
}

// Remind sends each member the reminder they're due, from 8 in the morning at the house. It runs
// every few minutes, and catches up after the server's been off.
//
// A daily reminder is only about what has come due since the last one, so an old chore doesn't nag
// every morning.
func Remind(ctx context.Context) error {
	houses, err := model.Query[models.House]().OrderBy("id").Get(ctx)
	if err != nil || len(houses) == 0 {
		return err
	}
	location, err := time.LoadLocation(houses[0].Timezone)
	if err != nil {
		location = time.UTC
	}
	if date.Now(ctx).In(location).Hour() < 8 {
		return nil
	}

	today := houses[0].Today(ctx)
	members, err := model.Query[models.User]().WhereNe("remind", "never").
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereNull("reminded_on").OrWhereLt("reminded_on", today)
		}).Get(ctx)
	if err != nil {
		return err
	}

	for _, member := range members {
		if member.Remind == "weekly" && today.Weekday() != time.Saturday {
			continue
		}
		after, until := member.RemindedOn, today
		if member.Remind == "weekly" {
			after, until = nil, today.AddDays(7)
		}
		lines, err := news(ctx, houses, after, until)
		if err != nil {
			return err
		}

		// Marked first, so a phone that fails isn't tried again all day...
		if err := model.Update(ctx, &member, db.Values{"reminded_on": &today}); err != nil {
			return err
		}
		if len(lines) == 0 {
			continue
		}
		title := "The house needs you"
		if member.Remind == "weekly" {
			title = "This week at the house"
		}
		if err := Send(ctx, &member, Message{Title: title, Body: strings.Join(lines, "\n"), Path: "/todo"}); err != nil {
			slog.ErrorContext(ctx, "A reminder wasn't delivered", "member", member.ID, "error", err)
		}
	}

	return nil
}

func news(ctx context.Context, houses []models.House, after *date.Date, until date.Date) ([]string, error) {
	lines := []string{}
	for _, house := range houses {
		needs, err := actions.Need(models.WithHouse(ctx, &house), 7)
		if err != nil {
			return nil, err
		}
		found := needs.Between(after, until)
		for _, thing := range needs.Warranties {
			// Once, a month ahead: when the warning date falls in the same stretch...
			if warned := thing.WarrantyUntil.AddDays(-30); after == nil || warned.After(*after) {
				found = append(found, thing.Name+" warranty ends "+thing.WarrantyUntil.Format("January 2"))
			}
		}
		for _, name := range found {
			if len(houses) > 1 {
				name = house.Name + ": " + name
			}
			lines = append(lines, name)
		}
	}

	return lines, nil
}
