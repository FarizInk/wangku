package feature_test

// Ported from backend/tests/web.auth.test.ts, plus the CSRF wiring, login
// throttling and layout structure that the Go port adds.

import (
	"net/http"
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

func TestWebLoginWrongPasswordIs401WithError(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")

	signIn(client, "admin", "salahpassword").
		AssertStatus(http.StatusUnauthorized).
		AssertSee("Incorrect username or password").
		AssertSee(`value="admin"`).
		AssertGuest()
	signIn(client, "nobody", "pw123456").AssertStatus(http.StatusUnauthorized).AssertSee("Incorrect username or password")
	signIn(client, "", "").AssertStatus(http.StatusUnauthorized).AssertSee("Incorrect username or password")
}

func TestWebLoginRejectsInactiveUser(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "budi", "pw123456")
	deactivate(t, client, &user)

	signIn(client, "budi", "pw123456").AssertStatus(http.StatusUnauthorized).AssertGuest()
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

func TestLoginPageHasTheForm(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().
		AssertSee(`name="username"`).
		AssertSee(`name="password"`).
		AssertSee(`name="_token"`).
		AssertSee("<title>Sign in · Wangku</title>")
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
		signIn(client, "admin", "wrong").AssertStatus(http.StatusUnauthorized)
	}
	signIn(client, "admin", "pw123456").
		AssertStatus(http.StatusTooManyRequests).
		AssertSee("Too many sign-in attempts. Try again in a minute.").
		AssertGuest()
	// Another IP is not held back.
	signIn(client.NewBrowser().WithIP("203.0.113.7"), "admin", "pw123456").AssertAuthenticatedAs(&user)

	client.Travel(2 * time.Minute)
	signIn(client, "admin", "pw123456").AssertAuthenticatedAs(&user)
}

func TestLayoutMatchesBunShell(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	// /unduh is still an html/template page in layout.html.
	res := client.ActingAs(&admin).Get("/unduh").AssertOK()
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

	regular := client.Create(factories.User)
	client.ActingAs(&regular).Get("/unduh").AssertOK().AssertDontSee(`href="/admin"`)
}

func TestGuestLayoutIsFullWidth(t *testing.T) {
	res := tests.New(t).Get("/login").AssertOK().
		AssertSee(`<main class="max-w-6xl mx-auto px-4 md:px-8 py-6">`).
		AssertDontSee("<aside")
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
