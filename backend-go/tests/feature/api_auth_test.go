package feature_test

import (
	"context"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/passwords"
	"app/tests"
)

// makeUser inserts an active user whose password is plain.
func makeUser(t *testing.T, ctx context.Context, username, plain string) string {
	t.Helper()
	hash, err := passwords.Hash(plain)
	if err != nil {
		t.Fatal(err)
	}
	id := "id-" + username
	if _, err := db.Exec(ctx, `INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, 'user', '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, id, username, hash); err != nil {
		t.Fatal(err)
	}

	return id
}

func login(t *testing.T, client *laraveltest.Client, username, password string) string {
	t.Helper()
	res := client.PostJSON("/api/auth/login", map[string]string{"username": username, "password": password}).AssertOK()

	return res.JSON[struct {
		Token string `json:"token"`
	}]().Token
}

func assertError(t *testing.T, res *webtest.Response, status int, message string) {
	t.Helper()
	res.AssertStatus(status)
	if want := `{"error":"` + message + `"}`; res.Body != want {
		t.Errorf("body = %s, want %s", res.Body, want)
	}
}

func TestLoginCorrectReturnsTokenAndUser(t *testing.T) {
	client := tests.New(t)
	id := makeUser(t, client.Context(), "admin", "rahasia123")

	res := client.PostJSON("/api/auth/login", map[string]string{"username": "admin", "password": "rahasia123"}).AssertOK()
	body := res.JSON[struct {
		Token string            `json:"token"`
		User  map[string]string `json:"user"`
	}]()
	if len(body.Token) <= 20 {
		t.Errorf("token %q too short", body.Token)
	}
	if body.User["id"] != id || body.User["username"] != "admin" || body.User["role"] != "user" || len(body.User) != 3 {
		t.Errorf("user = %v", body.User)
	}
	// The returned token is a real session the bearer guard accepts.
	client.WithToken(body.Token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "rahasia123", "newPassword": "baru12345"}).AssertStatus(http.StatusNoContent)
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client.Context(), "admin", "rahasia123")
	inactive := makeUser(t, client.Context(), "gone", "rahasia123")
	if _, err := db.Exec(client.Context(), "UPDATE users SET active = 0 WHERE id = ?", inactive); err != nil {
		t.Fatal(err)
	}

	for name, body := range map[string]any{
		"wrong password": map[string]string{"username": "admin", "password": "salah"},
		"unknown user":   map[string]string{"username": "nobody", "password": "rahasia123"},
		"inactive user":  map[string]string{"username": "gone", "password": "rahasia123"},
		"empty username": map[string]string{"username": "", "password": "rahasia123"},
		"empty password": map[string]string{"username": "admin", "password": ""},
		"missing fields": map[string]string{},
		"wrong types":    map[string]int{"username": 1, "password": 2},
		"null body":      nil,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, client.PostJSON("/api/auth/login", body), http.StatusUnauthorized, "invalid")
		})
	}
}

func TestProtectedRouteWithoutOrWithFakeTokenIs401Unauthorized(t *testing.T) {
	client := tests.New(t)

	assertError(t, client.PostJSON("/api/auth/change-password", map[string]string{}), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.WithToken("palsu").PostJSON("/api/auth/change-password", map[string]string{}), http.StatusUnauthorized, "unauthorized")
	// A browser-style request (no JSON Accept) gets the same API body, not a redirect.
	assertError(t, client.Post("/api/auth/change-password", nil), http.StatusUnauthorized, "unauthorized")
}

func TestTokenOfDeactivatedUserIs401(t *testing.T) {
	client := tests.New(t)
	id := makeUser(t, client.Context(), "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")
	probe := map[string]string{"oldPassword": "pw123456", "newPassword": "apapun123"}

	client.WithToken(token).PostJSON("/api/auth/change-password", probe).AssertStatus(http.StatusNoContent)
	if _, err := db.Exec(client.Context(), "UPDATE users SET active = 0 WHERE id = ?", id); err != nil {
		t.Fatal(err)
	}
	assertError(t, client.WithToken(token).PostJSON("/api/auth/change-password", probe), http.StatusUnauthorized, "unauthorized")
}

func TestChangePasswordThenLoginWithNew(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client.Context(), "sari", "pw123456")
	token := login(t, client, "sari", "pw123456")

	res := client.WithToken(token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "pw123456", "newPassword": "baru12345"}).AssertStatus(http.StatusNoContent)
	if res.Body != "" {
		t.Errorf("204 body = %q", res.Body)
	}
	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": "sari", "password": "pw123456"}), http.StatusUnauthorized, "invalid")
	login(t, client, "sari", "baru12345")
}

func TestChangePasswordValidation(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client.Context(), "caca", "pw123456")
	token := login(t, client, "caca", "pw123456")
	authed := client.WithToken(token)

	const invalid = "oldPassword/newPassword invalid (new must be ≥ 8 chars)"
	assertError(t, authed.PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "salah", "newPassword": "baru12345"}), http.StatusBadRequest, "incorrect current password")
	assertError(t, authed.PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "pw123456", "newPassword": "short"}), http.StatusBadRequest, invalid)
	assertError(t, authed.PostJSON("/api/auth/change-password", map[string]string{"newPassword": "baru12345"}), http.StatusBadRequest, invalid)
	assertError(t, authed.PostJSON("/api/auth/change-password", map[string]int{"oldPassword": 1, "newPassword": 2}), http.StatusBadRequest, invalid)
	assertError(t, authed.PostJSON("/api/auth/change-password", nil), http.StatusBadRequest, invalid)
	// Nothing changed: the old password still logs in.
	login(t, client, "caca", "pw123456")
}

func TestCredentialsAreNotTrimmed(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client.Context(), "admin", "  spaced pw  ")

	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": " admin", "password": "  spaced pw  "}), http.StatusUnauthorized, "invalid")
	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": "admin", "password": "spaced pw"}), http.StatusUnauthorized, "invalid")
	token := login(t, client, "admin", "  spaced pw  ")
	// A new password of 8 spaces is 8 chars to zod; it must not be trimmed to empty.
	client.WithToken(token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "  spaced pw  ", "newPassword": "        "}).AssertStatus(http.StatusNoContent)
	login(t, client, "admin", "        ")
}

func TestMalformedBodies(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client.Context(), "caca", "pw123456")
	token := login(t, client, "caca", "pw123456")

	assertError(t, client.PostBody("/api/auth/login", "application/json", []byte("{bad")), http.StatusUnauthorized, "invalid")
	assertError(t, client.WithToken(token).PostBody("/api/auth/change-password", "application/json", []byte("{bad")),
		http.StatusBadRequest, "oldPassword/newPassword invalid (new must be ≥ 8 chars)")
}

// JSON input reaches handlers byte-for-byte: no trimming, "" stays "".
func TestInputIsNotTrimmedOrNulled(t *testing.T) {
	client := tests.New(t, laraveltest.OptionFunc(func(t testing.TB, o *laravel.Options) {
		api := o.Routes.API
		o.Routes.API = func(route *routing.Router, cfg *config.Config) {
			route.Post("/echo", func(r *web.Request) *web.Response {
				in, err := r.Bind[struct {
					A string  `json:"a"`
					B *string `json:"b"`
					C *string `json:"c"`
				}]()
				if err != nil {
					return web.Fail(err)
				}

				return web.JSON(in)
			})
			api(route, cfg)
		}
	}))

	res := client.PostJSON("/api/echo", map[string]any{"a": "  x ", "b": "", "c": nil}).AssertOK()
	if want := `{"a":"  x ","b":"","c":null}`; res.Body != want {
		t.Errorf("body = %s, want %s", res.Body, want)
	}
}
