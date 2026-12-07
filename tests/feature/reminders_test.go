package feature_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"honeydew/models"
	"honeydew/notify"
	"honeydew/tests"
)

func mailing() laraveltest.Option {
	return laraveltest.Env(map[string]string{"MAIL_MAILER": "smtp"})
}

func TestADailyReminderIsOnlyAboutWhatsNew(t *testing.T) {
	c := tests.New(t, mailing())
	emails := mailtest.New(c)
	owner, house := tests.Household(t, c)
	tests.Must(t, model.Update(c.Context(), owner, db.Values{"remind_by_email": true}))
	for name, due := range map[string]string{"Old chore": "2026-12-01", "New chore": "2026-12-08"} {
		tests.Must(t, model.Create(c.Context(), &models.Upkeep{HouseID: house.ID, Name: name, Every: 1, Unit: "years", DueOn: tests.Date(t, due)}))
	}

	at := func(day, hour int) int {
		c.TravelTo(time.Date(2026, 12, day, hour+5, 0, 0, 0, time.UTC)) // Michigan is five hours behind...
		tests.Must(t, notify.Remind(c.Context()))

		return len(emails.Emails())
	}
	for _, step := range []struct{ day, hour, sent int }{{6, 7, 0}, {6, 8, 1}, {6, 12, 1}, {7, 8, 1}, {8, 9, 2}, {9, 9, 2}} {
		if sent := at(step.day, step.hour); sent != step.sent {
			t.Fatalf("by December %d at %d:00, %d emails went out; want %d", step.day, step.hour, sent, step.sent)
		}
	}
	last := emails.Emails()[1]
	if !strings.Contains(last.Text, "New chore") || strings.Contains(last.Text, "Old chore") {
		t.Errorf("the second reminder says %q", last.Text)
	}
}

func TestResettingAPasswordByEmail(t *testing.T) {
	c := tests.New(t, mailing())
	emails := mailtest.New(c)
	tests.Household(t, c)

	c.PostJSON("/forgot-password", map[string]any{"email": "nobody@home.test"})
	emails.AssertNothingSent()
	c.PostJSON("/forgot-password", map[string]any{"email": "olive@home.test"})

	sent := append(emails.Emails(), queued(emails)...)
	if len(sent) != 1 {
		t.Fatalf("%d emails went out", len(sent))
	}
	_, link, _ := strings.Cut(sent[0].Text, "/reset-password/")
	token, _, _ := strings.Cut(link, "?")
	c.Get("/reset-password/" + token + "?email=olive%40home.test").AssertOK()
	c.PostJSON("/reset-password", map[string]any{"token": token, "email": "olive@home.test", "password": "battery staple"}).AssertRedirect("/")
	c.NewBrowser().PostJSON("/login", map[string]any{"email": "olive@home.test", "password": "battery staple"}).AssertRedirect("/")
}

func queued(emails *mailtest.Fake) []*mail.Email {
	found := []*mail.Email{}
	for _, email := range emails.QueuedEmails() {
		found = append(found, email.Email)
	}

	return found
}

func TestAPhoneGetsNotifiedUntilItsGone(t *testing.T) {
	c := tests.New(t)
	owner, _ := tests.Household(t, c)
	status, calls := http.StatusCreated, 0
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if !strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") || r.Header.Get("Content-Encoding") != "aes128gcm" {
			t.Errorf("the push service got %v", r.Header)
		}
		w.WriteHeader(status)
	}))
	defer service.Close()

	phone, err := ecdh.P256().GenerateKey(rand.Reader)
	tests.Must(t, err)
	tests.Must(t, model.Create(c.Context(), &models.PushSubscription{
		UserID: owner.ID, Endpoint: service.URL, Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
		P256dh: base64.RawURLEncoding.EncodeToString(phone.PublicKey().Bytes()),
	}))

	message := notify.Message{Title: "Hello", Body: "There", Path: "/"}
	tests.Must(t, notify.Everyone(c.Context(), message))
	status = http.StatusGone
	tests.Must(t, notify.Everyone(c.Context(), message))
	tests.Must(t, notify.Everyone(c.Context(), message))
	if calls != 2 {
		t.Errorf("the push service was called %d times; want 2", calls)
	}
}
