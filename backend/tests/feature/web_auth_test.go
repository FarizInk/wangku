package feature_test

// Ported from backend/tests/web.auth.test.ts, plus the CSRF wiring, login
// throttling and layout structure that the Go port adds.

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

// signIn posts the real login form, as a browser does.
func signIn(client *laraveltest.Client, username, password string) *webtest.Response {
	return client.Post("/login", url.Values{"username": {username}, "password": {password}})
}

func TestWebLoginRedirectsHomeWithSessionCookie(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "admin", "pw123456")

	res := signIn(client.WithoutRedirects(), "admin", "pw123456").
		AssertFound().
		AssertHeader("Location", "/").
		AssertAuthenticatedAs(&user)
	if c := sessionCookie(t, res.Header); !c.HttpOnly {
		t.Errorf("session cookie = %+v, want HttpOnly", c)
	}
}

// attempt posts the sign-in form the way the Login page does: an Inertia
// visit from /login that is not followed, so the redirect can be read.
func attempt(client *laraveltest.Client, username, password string) *webtest.Response {
	return signIn(client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost/login"), username, password)
}

// A rejected sign-in goes back to /login with the message on the username
// field, whatever was wrong, and signs nobody in.
func TestWebLoginRejectionGoesBackWithTheMessage(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	for _, c := range [][2]string{{"admin", "salahpassword"}, {"nobody", "pw123456"}, {"", ""}} {
		attempt(client, c[0], c[1]).
			AssertRedirect("/login").
			AssertInvalidMessage("username", "Incorrect username or password").
			AssertGuest()
	}
}

// The old username comes back in the Login page's props; the password never.
func TestWebLoginRejectionKeepsTheUsername(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	attempt(client, "admin", "salahpassword").AssertRedirect("/login")
	client.Get("/login").AssertOK().
		AssertInertia("Login").
		AssertProp("username", "admin").
		AssertProp("errors.username", "Incorrect username or password").
		AssertDontSee("salahpassword")
}

func TestWebLoginRejectsInactiveUser(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "budi", "pw123456")
	deactivate(t, client, &user)

	attempt(client, "budi", "pw123456").AssertRedirect("/login").AssertInvalid("username").AssertGuest()
}

func TestWebLoginTrimsUsername(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "admin", "pw123456")

	signIn(client.WithoutRedirects(), "  admin ", "pw123456").AssertFound().AssertAuthenticatedAs(&user)
}

func TestSignedInHomeShowsTheShell(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	signIn(client, "admin", "pw123456").AssertOK().
		AssertInertia("Home").
		AssertProp("auth.user.username", "admin")
}

func TestLogoutEndsTheSessionAndShowsTheLanding(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")
	signIn(client, "admin", "pw123456").AssertAuthenticated()

	client.WithoutRedirects().Post("/logout", nil).AssertFound().AssertHeader("Location", "/login").AssertGuest()
	client.Get("/").AssertOK().AssertInertia("Landing").AssertProp("auth.user", nil)
}

func TestLoginPageIsTheCover(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertInertia("Login").
		AssertProp("auth.user", nil).
		AssertSee("Sign in · Wangku")
}

// A guest's Inertia visit to a signed-in page ends on the Login component.
func TestGuestVisitToRecapEndsOnLogin(t *testing.T) {
	client := tests.New(t)

	stale := client.WithoutRedirects().WithHeader("X-Inertia", "true").Get("/rekap")
	client.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", stale.Header.Get("X-Inertia-Version")).
		Get("/rekap").AssertOK().AssertInertia("Login")
}

func TestLoginPageSendsSignedInUsersHome(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")
	signIn(client, "admin", "pw123456")

	// RedirectIfAuthenticated sends them to the route named "home" as an
	// absolute URL without the trailing slash ("http://example.com"), which
	// a browser resolves to "/".
	res := client.WithoutRedirects().Get("/login").AssertFound()
	if to, err := url.Parse(res.Header.Get("Location")); err != nil || strings.TrimSuffix(to.Path, "/") != "" {
		t.Errorf("Location = %q, want the site root", res.Header.Get("Location"))
	}
}

func TestLoginRejectsCrossSiteFormWithoutToken(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	signIn(client.WithHeader("Sec-Fetch-Site", "cross-site"), "admin", "pw123456").
		AssertForbidden().
		AssertGuest()
}

// Five wrong passwords a minute per username and IP; the sixth attempt is
// refused even with the right password, until the minute passes.
func TestWebLoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "admin", "pw123456")

	for range 5 {
		attempt(client, "admin", "wrong").AssertInvalidMessage("username", "Incorrect username or password")
	}
	attempt(client, "admin", "pw123456").
		AssertRedirect("/login").
		AssertInvalidMessage("username", "Too many sign-in attempts. Try again in a minute.").
		AssertGuest()
	// Another IP is not held back.
	signIn(client.NewBrowser().WithIP("203.0.113.7"), "admin", "pw123456").AssertAuthenticatedAs(&user)

	client.Travel(2 * time.Minute)
	signIn(client, "admin", "pw123456").AssertAuthenticatedAs(&user)
}

func TestLayoutMatchesBunShell(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	// /admin is the last html/template page in layout.html (until Tasks 8-9).
	res := client.ActingAs(&admin).Get("/admin").AssertOK()
	for _, fragment := range []string{
		`<html lang="en">`,
		`<meta name="viewport" content="width=device-width, initial-scale=1">`,
		`var pref = localStorage.getItem("w-theme")`,
		`<link rel="stylesheet" href="/app.css">`,
		`<script src="/htmx.min.js" defer></script>`,
		`<script src="/lucide.min.js" defer></script>`,
		`<body class="min-h-screen bg-w-void text-w-ink"`,
		`<aside class="hidden lg:flex flex-col fixed inset-y-0 left-0 w-56 bg-w-surface border-r border-w-halo p-4 z-40">`,
		`<a href="/rekap" data-nav="/rekap" class="w-motion-sm flex items-center gap-3 px-4 py-2.5 rounded-xl text-sm font-medium text-w-soft hover:bg-w-halo hover:text-w-brand ">`,
		`<a href="/admin" data-nav="/admin"`,
		`<form method="post" action="/logout">`,
		`<header class="lg:hidden flex items-center justify-between px-4 py-3 border-b border-w-halo bg-w-surface sticky top-0 z-40">`,
		`<nav class="lg:hidden fixed bottom-0 inset-x-0 z-40 bg-w-surface border-t border-w-halo pb-[env(safe-area-inset-bottom)]">`,
		`<main class="max-w-5xl mx-auto lg:ml-0 lg:px-10 px-4 py-6 pb-24 lg:pb-10">`,
	} {
		if !strings.Contains(res.Body, fragment) {
			t.Errorf("layout lacks %s", fragment)
		}
	}
	assertCSRFWired(t, res.Body)

}

// assertCSRFWired checks that htmx requests carry the session's CSRF token
// and that every form posts it.
func assertCSRFWired(t *testing.T, body string) {
	t.Helper()
	_, after, ok := strings.Cut(body, `hx-headers='{"X-CSRF-TOKEN": "`)
	if !ok {
		t.Fatalf("<body> has no hx-headers CSRF header")
	}
	token, _, _ := strings.Cut(after, `"`)
	if token == "" {
		t.Fatalf("hx-headers CSRF token is empty")
	}
	if forms, fields := strings.Count(body, "<form"), strings.Count(body, `<input type="hidden" name="_token" value="`+token+`"`); forms != fields {
		t.Errorf("%d forms but %d CSRF fields with the htmx token", forms, fields)
	}
}
