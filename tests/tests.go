// Package tests builds a Honeydew for feature tests, with a household and a house to start from.
package tests

import (
	"context"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"honeydew/bootstrap"
	"honeydew/models"
)

func New(t testing.TB, more ...laraveltest.Option) *laraveltest.Client {
	options := []laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "sqlite:storage/test.sqlite",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SESSION_DRIVER":       "memory",
		}),
		laraveltest.FakeDisk(models.PapersDisk),
		laraveltest.RefreshDatabase,
	}

	return laraveltest.New(t, bootstrap.Options(), append(options, more...)...)
}

// Household is an owner with a house, signed in.
func Household(t testing.TB, c *laraveltest.Client) (*models.User, *models.House) {
	t.Helper()
	house := House(t, c, "Home")

	return Member(t, c, "Olive", true), house
}

func House(t testing.TB, c *laraveltest.Client, name string) *models.House {
	t.Helper()
	house := models.House{Name: name, Timezone: "America/Detroit", CalendarToken: str.Random(40)}
	Must(t, model.Create(c.Context(), &house))

	return &house
}

func Member(t testing.TB, c *laraveltest.Client, name string, owner bool) *models.User {
	t.Helper()
	password, err := hash.Make(c.Context(), "correct horse")
	Must(t, err)
	user := models.User{Name: name, Email: str.Slug(name) + "@home.test", Password: password, Owner: owner, Remind: "daily"}
	Must(t, model.Create(c.Context(), &user))

	return &user
}

// In is a context for working with a house's records directly.
func In(c *laraveltest.Client, house *models.House) context.Context {
	return models.WithHouse(c.Context(), house)
}

func Date(t testing.TB, text string) date.Date {
	t.Helper()
	day, err := date.Parse(text)
	Must(t, err)

	return day
}

func Must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
