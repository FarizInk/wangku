// Package apierr shapes every /api error the way the Bun backend did:
// {"error": "<message>"}.
package apierr

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// JSON answers with status and {"error": msg}.
func JSON(status int, msg string) *web.Response {
	return web.JSON(map[string]string{"error": msg}).WithStatus(status)
}

// Render is the application's web.Errors.Render hook. A guest stopped by any
// auth guard on a /api route or on /photo/{id} answers 401
// {"error":"unauthorized"} instead of the framework's
// {"message":"Unauthenticated."} (or a login redirect), so every
// bearer-protected route, present and future, gets Bun's body. Everything
// else falls through to the framework's default rendering.
func Render(r *web.Request, err error) *web.Response {
	if errors.Is(err, auth.ErrUnauthenticated) && (IsAPI(r) || strings.HasPrefix(r.URL.Path, "/photo/")) {
		return JSON(401, "unauthorized")
	}

	return nil
}

// IsAPI reports whether the request targets the /api prefix.
func IsAPI(r *web.Request) bool {
	return r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/")
}
