// Package apitokens issues and checks the Android client's bearer tokens.
// Only the SHA-256 hex of a token is stored, so a leaked database leaks no
// working token.
package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	// Lifetime is how long a token stays valid after it is issued.
	Lifetime = 180 * 24 * time.Hour
	// touchEvery limits last_used_at writes to one per token per hour.
	touchEvery = time.Hour
)

// Issue creates a token for user and returns its plain text (64 hex chars),
// which is never stored.
func Issue(ctx context.Context, user *models.User) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	plain := hex.EncodeToString(raw)
	token := models.APIToken{UserID: user.ID, TokenHash: hashOf(plain), ExpiresAt: date.Now(ctx).UTC().Add(Lifetime)}
	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

// User is the request guard for auth.Via: the active user owning the
// request's unexpired bearer token, or nil.
func User(r *web.Request) (*models.User, error) {
	plain := Current(r)
	if plain == "" {
		return nil, nil
	}
	token, err := model.Query[models.APIToken]().WhereEq("token_hash", hashOf(plain)).WhereFuture("expires_at").First(r)
	if found, err := auth.Found(&token, err); found == nil {
		return nil, err
	}
	user, err := models.Users{}.Find(r, token.UserID)
	if user == nil {
		return nil, err
	}
	now := date.Now(r).UTC()
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= touchEvery {
		if err := model.Update(r, &token, db.Values{"last_used_at": now}); err != nil {
			return nil, err
		}
	}

	return user, nil
}

// UserOrSession is the guard for routes both clients use (GET /photo/{id}):
// the bearer token's user, else the web session's user, as Bun's photoAuth
// did. It belongs on the web group, where auth.Session has already loaded
// the session's user.
func UserOrSession(r *web.Request) (*models.User, error) {
	user, err := User(r)
	if user != nil || err != nil {
		return user, err
	}

	return auth.User[models.User](r), nil
}

// Current returns the plain bearer token of the request, or "".
func Current(r *web.Request) string {
	return r.BearerToken()
}

// RevokeAll deletes every token of the user.
func RevokeAll(ctx context.Context, userID string) error {
	_, err := model.Query[models.APIToken]().WhereEq("user_id", userID).Delete(ctx)

	return err
}

// RevokeOthers deletes the user's tokens except keepPlain.
func RevokeOthers(ctx context.Context, userID, keepPlain string) error {
	_, err := model.Query[models.APIToken]().WhereEq("user_id", userID).WhereNe("token_hash", hashOf(keepPlain)).Delete(ctx)

	return err
}

func hashOf(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
