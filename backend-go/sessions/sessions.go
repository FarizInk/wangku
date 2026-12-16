// Package sessions issues bearer tokens for the Android client and backs the
// wangku_session cookie, storing them hashed in api_tokens. Temporary: R2
// replaces it with apitokens and the framework's session login.
package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	// CookieName is the browser cookie Bun issued; it stays unencrypted.
	CookieName = "wangku_session"
	// Lifetime is how long a token stays valid.
	Lifetime = 180 * 24 * time.Hour
	// CookieLifetime is the cookie's max-age.
	CookieLifetime = 30 * 24 * time.Hour
)

// Create stores a token for userID and returns it (64 hex chars).
func Create(ctx context.Context, userID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	err := model.Create(ctx, &models.APIToken{UserID: userID, TokenHash: hashOf(token), ExpiresAt: date.Now(ctx).UTC().Add(Lifetime)})
	if err != nil {
		return "", err
	}

	return token, nil
}

// Find returns the active user owning an unexpired token, or sql.ErrNoRows
// when there is none.
func Find(ctx context.Context, token string) (*models.User, error) {
	if token == "" {
		return nil, sql.ErrNoRows
	}
	row, err := model.Query[models.APIToken]().WhereEq("token_hash", hashOf(token)).WhereGt("expires_at", date.Now(ctx).UTC()).First(ctx)
	if err != nil {
		return nil, err
	}
	user, err := model.Query[models.User]().WhereEq("id", row.UserID).WhereEq("active", true).First(ctx)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Delete removes the token; deleting an unknown token is not an error.
func Delete(ctx context.Context, token string) error {
	_, err := model.Query[models.APIToken]().WhereEq("token_hash", hashOf(token)).Delete(ctx)

	return err
}

func hashOf(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func guardUser(r *web.Request, token string) (*models.User, error) {
	user, err := Find(r, token)

	return auth.Found(user, err)
}

// Bearer authenticates `Authorization: Bearer <token>`. Use with auth.Via.
func Bearer(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	return guardUser(r, token)
}

// Cookie authenticates the wangku_session cookie. Use with auth.Via.
func Cookie(r *web.Request) (*models.User, error) {
	c, err := r.Cookie(CookieName)
	if err != nil || c.Value == "" {
		return nil, nil
	}

	return guardUser(r, c.Value)
}

// BearerOrCookie tries the bearer token first, then the cookie (v0.3.0 guards
// have no Or). Use with auth.Via.
func BearerOrCookie(r *web.Request) (*models.User, error) {
	user, err := Bearer(r)
	if user != nil || err != nil {
		return user, err
	}

	return Cookie(r)
}

// SetCookie attaches the session cookie: HttpOnly, SameSite Lax, path /,
// 30 days, Secure in production.
func SetCookie(resp *web.Response, r *web.Request, token string) *web.Response {
	c := cookie.New(CookieName, token, CookieLifetime)
	c.Path = "/"
	c.SameSite = http.SameSiteLaxMode
	c.Secure = config.From(r).App.Env == config.Production

	return resp.WithCookie(c)
}

// ClearCookie tells the browser to drop the session cookie.
func ClearCookie(resp *web.Response, r *web.Request) *web.Response {
	c := cookie.Forget(CookieName)
	c.Path = "/"
	c.SameSite = http.SameSiteLaxMode
	c.Secure = config.From(r).App.Env == config.Production

	return resp.WithCookie(c)
}
