package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/webtest"

	"app/tests"
)

func TestUnknownWebURLRendersTheErrorPage(t *testing.T) {
	res := tests.New(t).Get("/nope").
		AssertStatus(404).
		AssertInertia("Error").
		AssertProp("error.status", 404).
		AssertTitle("Not Found · Wangku")
	// The server owns the title; the page adds none of its own.
	if n := strings.Count(res.Body, "<title"); n > 1 {
		t.Errorf("%d <title> elements, want at most 1", n)
	}
}

// Baseline recorded before Inertia was wired: the framework answers unknown
// /api paths itself with a JSON 404, whatever the Accept header says.
func TestUnknownAPIURLStaysJSON(t *testing.T) {
	tests.New(t).Get("/api/nope").
		AssertStatus(404).
		AssertHeader("Content-Type", "application/json").
		AssertJSON(map[string]string{"message": "Not Found"})

	tests.New(t).WithHeader("Accept", "application/json").Get("/api/nope").
		AssertStatus(404).
		AssertHeader("Content-Type", "application/json").
		AssertJSON(map[string]string{"message": "Not Found"})
}

func TestHealthzAndUpUnchanged(t *testing.T) {
	tests.New(t).Get("/healthz").
		AssertOK().
		AssertJSON(map[string]bool{"ok": true}).
		AssertHeaderMissing("Set-Cookie")

	tests.New(t).Get("/up").AssertOK()
}

func TestInertiaVisitAsGuestGoesToLogin(t *testing.T) {
	// A visit with a stale asset version is answered 409 with the current one;
	// the client reloads and repeats it with that version.
	stale := tests.New(t).WithoutRedirects().WithHeader("X-Inertia", "true").Get("/rekap")
	version := stale.Header.Get("X-Inertia-Version")

	res := tests.New(t).WithoutRedirects().
		WithHeader("X-Inertia", "true").
		WithHeader("X-Inertia-Version", version).
		Get("/rekap")
	if res.Status != 302 && res.Status != 303 {
		t.Fatalf("status = %d, want a redirect", res.Status)
	}
	res.AssertRedirect("/login")
}

func TestSharedAuthUserForSignedInPages(t *testing.T) {
	client, _ := webUser(t, "budi")

	client.Get("/nope").
		AssertStatus(404).
		AssertInertia("Error").
		AssertProp("auth.user.username", "budi")

	client.Get("/rekap").
		AssertOK().
		AssertInertia("Recap").
		AssertProp("auth.user.username", "budi").
		AssertProp("auth.user.is_admin", false).
		AssertProp("appName", "Wangku")
}

// The Shell's Log out is router.post: Inertia sends the XSRF-TOKEN cookie
// back as X-XSRF-TOKEN. Signing in rotates the session token, so a token
// read from the guest /login document is stale by then. Requests without
// Sec-Fetch-Site (plain HTTP, older browsers) must carry the current one,
// and a missing or stale token is refused.
func TestShellLogoutPostsTheCurrentXSRFToken(t *testing.T) {
	tests.QuietSeeders(t)
	client := tests.New(t).Seed("bootstrap")
	user := makeUser(t, client, "budi", "pw123456")
	xsrf := func(res *webtest.Response) string {
		for _, c := range (&http.Response{Header: res.Header}).Cookies() {
			if c.Name == "XSRF-TOKEN" {
				token, _ := url.QueryUnescape(c.Value)
				return token
			}
		}
		return ""
	}
	stale := xsrf(client.Get("/login").AssertOK())
	signIn(client, "budi", "pw123456").AssertAuthenticatedAs(&user)
	current := xsrf(client.Get("/rekap").AssertOK().AssertInertia("Recap"))
	if stale == "" || current == "" {
		t.Fatalf("no XSRF-TOKEN cookie (stale %q, current %q)", stale, current)
	}
	browser := client.WithoutRedirects().WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("X-Inertia", "true")

	browser.Post("/logout", nil).AssertStatus(403).AssertAuthenticatedAs(&user)
	browser.WithHeader("X-XSRF-TOKEN", stale).Post("/logout", nil).AssertStatus(403).AssertAuthenticatedAs(&user)

	browser.WithHeader("X-XSRF-TOKEN", current).Post("/logout", nil).
		AssertFound().
		AssertHeader("Location", "/login").
		AssertGuest()
}
