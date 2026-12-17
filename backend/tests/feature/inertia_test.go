package feature_test

import (
	"testing"

	"app/tests"
)

func TestUnknownWebURLRendersTheErrorPage(t *testing.T) {
	tests.New(t).Get("/nope").
		AssertStatus(404).
		AssertInertia("Error").
		AssertProp("error.status", 404)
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
