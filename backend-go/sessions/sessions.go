// Package sessions manages Wangku's own sessions table: bearer tokens for the
// Android client and the wangku_session cookie for the web app. It is separate
// from the framework session, which only carries CSRF and flash data.
package sessions

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/cookie"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/clock"
	"app/models"
)

const (
	// CookieName is the browser cookie Bun issued; it stays unencrypted.
	CookieName = "wangku_session"
	// Lifetime is how long a sessions row stays valid.
	Lifetime = 180 * 24 * time.Hour
	// CookieLifetime is the cookie's max-age.
	CookieLifetime = 30 * 24 * time.Hour
)

// Create inserts a session for userID and returns its token (64 hex chars,
// like Bun's two joined UUIDs).
func Create(ctx context.Context, userID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	now := date.Now(ctx).UTC()
	_, err := db.Exec(ctx, "INSERT INTO sessions (id, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		token, userID, clock.ISO(ctx), now.Add(Lifetime).Format("2006-01-02T15:04:05.000Z"))
	if err != nil {
		return "", err
	}

	return token, nil
}

// Find returns the active user owning an unexpired session token, or
// sql.ErrNoRows when there is none.
func Find(ctx context.Context, token string) (*models.User, error) {
	if token == "" {
		return nil, sql.ErrNoRows
	}
	user, err := db.SelectOne[models.User](ctx, `SELECT u.* FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.id = ? AND s.expires_at > ? AND u.active = 1`, token, clock.ISO(ctx))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Delete removes the session; deleting an unknown token is not an error.
func Delete(ctx context.Context, token string) error {
	_, err := db.Exec(ctx, "DELETE FROM sessions WHERE id = ?", token)

	return err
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
