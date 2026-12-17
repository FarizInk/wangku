package feature_test

// Ported from backend/tests/statics.test.ts: static assets are public, never
// redirected to the login page (a guard once ate them in Bun). The admin
// cases of that file belong to the admin port.

import (
	"net/http"
	"strings"
	"testing"

	"app/tests"
)

func TestStaticAssetsArePublic(t *testing.T) {
	client := tests.New(t)

	for path, contentType := range map[string]string{
		"/app.css":       "text/css",
		"/htmx.min.js":   "javascript",
		"/lucide.min.js": "javascript",
	} {
		res := client.Get(path).AssertOK()
		if got := res.Header.Get("Content-Type"); !strings.Contains(got, contentType) {
			t.Errorf("%s Content-Type = %q, want %s", path, got, contentType)
		}
	}
}

func TestStaticAssetsServeSignedInRegularUsers(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "budi", "pw123456")
	signIn(client, "budi", "pw123456").AssertAuthenticated()

	client.Get("/app.css").AssertOK()
}

// Uptime probes must not create a session (a row per hit with the database
// driver) nor receive cookies.
func TestHealthzStartsNoSession(t *testing.T) {
	res := tests.New(t).Get("/healthz").AssertStatus(http.StatusOK)

	assertBody(t, res.Body, `{"ok":true}`)
	if cookies := res.Header.Values("Set-Cookie"); len(cookies) > 0 {
		t.Errorf("/healthz set cookies %v", cookies)
	}
}
