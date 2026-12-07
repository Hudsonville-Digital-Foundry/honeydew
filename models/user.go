package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/mail"
)

// User is a member of the household. Every member sees every house; the owner also manages
// members and hands houses over.
type User struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Password      string  `json:"-"`
	RememberToken *string `json:"-"`
	Owner         bool    `json:"owner"`
	HouseID       *int64  `json:"-"`
	// Remind is never, daily (when something new comes due) or weekly (Saturdays, the week ahead).
	Remind        string     `json:"remind"`
	RemindByEmail bool       `json:"remind_by_email"`
	RemindedOn    *date.Date `json:"-"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// Reminders are how often a member can hear from the house.
var Reminders = []string{"never", "daily", "weekly"}

// PushSubscription is a phone or browser that shows a member's notifications.
type PushSubscription struct {
	ID        int64
	UserID    int64
	Endpoint  string
	P256dh    string `db:"p256dh"`
	Auth      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// PushKey identifies this Honeydew to push services. There's one, made the first time it's needed.
type PushKey struct {
	ID        int64
	Public    string
	Private   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type memberKey struct{}

// WithMember makes a member the current one outside a signed-in browser, for MCP.
func WithMember(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, memberKey{}, user)
}

func CurrentUser(ctx context.Context) *User {
	if user, ok := ctx.Value(memberKey{}).(*User); ok {
		return user
	}

	return auth.User[User](ctx)
}

// Invitation lets someone join the household with a link. Only the link's hash is kept.
type Invitation struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"-"`
}
