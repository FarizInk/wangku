// Package apierr shapes every /api error the way the Bun backend did:
// {"error": "<message>"}.
package apierr

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"
)

// JSON answers with status and {"error": msg}.
func JSON(status int, msg string) *web.Response {
	return web.JSON(map[string]string{"error": msg}).WithStatus(status)
}

// Render is the application's web.Errors.Render hook. A guest stopped by any
// auth guard on a /api route answers 401 {"error":"unauthorized"} instead of
// the framework's {"message":"Unauthenticated."} (or a login redirect), so
// every bearer-protected API route, present and future, gets Bun's body.
// Everything else falls through to the framework's default rendering.
func Render(r *web.Request, err error) *web.Response {
	if errors.Is(err, auth.ErrUnauthenticated) && IsAPI(r) {
		return JSON(401, "unauthorized")
	}

	if e, ok := errors.AsType[*web.Error](err); ok && e.Status == http.StatusBadRequest && e.Message == malformedJSON && IsAPI(r) {
		if b, ok := MalformedBody[r.URL.Path]; ok {
			return JSON(b.Status, b.Message)
		}
	}

	return nil
}

// malformedJSON is the framework's message when a JSON body does not parse;
// it is raised before any handler runs, so the answer is looked up by path.
const malformedJSON = "The request body is not valid JSON."

// Body is the answer for a body that is not JSON.
type Body struct {
	Status  int
	Message string
}

// MalformedBody holds what Bun answered for unparsable JSON, per endpoint
// (Bun treated it like an empty object). Later endpoints add their entry.
var MalformedBody = map[string]Body{
	"/api/auth/login":           {http.StatusUnauthorized, "invalid"},
	"/api/auth/change-password": {http.StatusBadRequest, "oldPassword/newPassword invalid (new must be ≥ 8 chars)"},
}

// IsAPI reports whether the request targets the /api prefix.
func IsAPI(r *web.Request) bool {
	return r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/")
}
