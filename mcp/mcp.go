// Package mcp lets Claude, or any other MCP client, look after the house as a member.
//
// Clients that support OAuth, such as claude.ai, connect with just the /mcp address and a consent
// screen. Clients that take a header use a token made in Settings.
package mcp

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"honeydew/models"
)

const (
	accessTTL  = time.Hour
	refreshTTL = 60 * 24 * time.Hour
)

// Client is an app that registered itself.
type Client struct {
	ID           int64
	ClientID     string
	Name         string
	RedirectURIs db.JSON[[]string] `db:"redirect_uris"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Client) TableName() string { return "mcp_clients" }

// Code is an approval waiting to be traded for tokens.
type Code struct {
	ID          int64
	CodeHash    string
	ClientID    string
	UserID      int64
	RedirectURI string `db:"redirect_uri"`
	Challenge   string
	ExpiresAt   time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Code) TableName() string { return "mcp_codes" }

// Token lets an app act as a member. One with a client came through OAuth; one without is a
// personal token and lasts until it's deleted. Only hashes are kept.
type Token struct {
	ID               int64      `json:"id"`
	UserID           int64      `json:"-"`
	Name             string     `json:"name"`
	ClientID         *string    `json:"-"`
	TokenHash        string     `json:"-"`
	RefreshHash      *string    `json:"-"`
	ExpiresAt        *time.Time `json:"-"`
	RefreshExpiresAt *time.Time `json:"-"`
	UsedAt           *time.Time `json:"used_at"`
	CreatedAt        time.Time  `json:"-"`
	UpdatedAt        time.Time  `json:"-"`
}

func (Token) TableName() string { return "mcp_tokens" }

// Personal makes a long-lived token, and returns its secret to show once.
func Personal(ctx context.Context, user *models.User, name string) (string, error) {
	secret := "hdp_" + str.Random(48)

	return secret, model.Create(ctx, &Token{UserID: user.ID, Name: name, TokenHash: hash(secret)})
}

// Connections are a member's connected apps and personal tokens.
func Connections(ctx context.Context, user *models.User) ([]Token, error) {
	return model.Query[Token]().WhereEq("user_id", user.ID).
		WhereGroup(func(q *model.Builder[Token]) *model.Builder[Token] {
			return q.WhereNull("client_id").OrWhereGt("refresh_expires_at", date.Now(ctx))
		}).OrderBy("id").Get(ctx)
}

// authenticate returns the member a bearer token belongs to, or nil.
func authenticate(ctx context.Context, bearer string) (*models.User, error) {
	token, err := model.Query[Token]().WhereEq("token_hash", hash(bearer)).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if token.ExpiresAt != nil && !token.ExpiresAt.After(date.Now(ctx)) {
		return nil, nil
	}

	user, err := model.Find[models.User](ctx, token.UserID)
	if err != nil {
		return nil, err
	}

	return &user, model.Update(ctx, &token, db.Values{"used_at": date.Now(ctx)})
}

func hash(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}

// Challenge is the S256 PKCE challenge for a verifier.
func Challenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func proves(verifier, challenge string) bool {
	return verifier != "" && subtle.ConstantTimeCompare([]byte(Challenge(verifier)), []byte(challenge)) == 1
}
