// Package loginthrottle limits password guessing on the web form and the
// API login alike, as the framework's authentication guide throttles login
// attempts: only failures count, a success clears them. Bun had no throttle;
// five wrong passwords a minute per username and IP is plenty for ~20
// invited users and stops online guessing.
package loginthrottle

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/rate"
	"go.laravel.com/web"
)

var limit = rate.PerMinute(5)

// Key is the throttle key of signing in as username from r's IP. Usernames
// count case-insensitively, so "Admin" and "admin" share one budget.
func Key(r *web.Request, username string) string {
	return "login:" + strings.ToLower(username) + "|" + r.IP()
}

// TooMany reports whether key has used up its failures for now.
func TooMany(ctx context.Context, key string) (bool, error) {
	_, err := rate.Check(ctx, key, limit)
	if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
		return true, nil
	}

	return false, err
}

// Failed counts a wrong username or password.
func Failed(ctx context.Context, key string) error {
	return rate.Hit(ctx, key, limit)
}

// Succeeded clears key's failures.
func Succeeded(ctx context.Context, key string) error {
	return rate.Clear(ctx, key)
}
