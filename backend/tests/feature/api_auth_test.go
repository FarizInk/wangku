package feature_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/apitokens"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// makeUser creates an active user whose password is plain.
func makeUser(t *testing.T, client *laraveltest.Client, username, plain string) models.User {
	t.Helper()
	hashed, err := hash.Make(client.Context(), plain)
	if err != nil {
		t.Fatal(err)
	}

	return client.Create(factories.User, func(u *models.User) {
		u.Username = username
		u.Password = hashed
	})
}

func deactivate(t *testing.T, client *laraveltest.Client, user *models.User) {
	t.Helper()
	if err := model.Update(client.Context(), user, db.Values{"active": false}); err != nil {
		t.Fatal(err)
	}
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
	// Like JSON.stringify: quotes and backslashes escaped, nothing else.
	if want := `{"error":"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(message) + `"}`; res.Body != want {
		t.Errorf("body = %s, want %s", res.Body, want)
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))

	return hex.EncodeToString(sum[:])
}

func TestLoginIssuesTokenThatAuthenticates(t *testing.T) {
	client := authClient(t)
	user := makeUser(t, client, "admin", "rahasia123")

	res := client.PostJSON("/api/auth/login", map[string]string{"username": "admin", "password": "rahasia123"}).AssertOK()
	body := res.JSON[struct {
		Token string            `json:"token"`
		User  map[string]string `json:"user"`
	}]()
	if len(body.Token) < 43 {
		t.Errorf("token %q too short for 32 random bytes", body.Token)
	}
	if body.User["id"] != user.ID || body.User["username"] != "admin" || body.User["role"] != "user" || len(body.User) != 3 {
		t.Errorf("user = %v", body.User)
	}
	client.WithToken(body.Token).GetJSON("/api/test/me").AssertOK().AssertJSON(map[string]string{"id": user.ID})
	// Logging in on /api starts no session.
	for _, line := range res.Header.Values("Set-Cookie") {
		if strings.HasPrefix(line, "wangku_session=") {
			t.Errorf("API login set a session cookie: %s", line)
		}
	}
}

func TestTokenStoredHashedOnly(t *testing.T) {
	client := authClient(t)
	now := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	client.TravelTo(now)
	user := makeUser(t, client, "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")
	ctx := client.Context()

	rows, err := model.Query[models.APIToken]().Get(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("tokens = %+v, %v", rows, err)
	}
	row := rows[0]
	if row.UserID != user.ID || row.TokenHash != sha256Hex(token) || row.LastUsedAt != nil {
		t.Errorf("row = %+v", row)
	}
	if !row.ExpiresAt.Equal(now.Add(180 * 24 * time.Hour)) {
		t.Errorf("expires_at = %v, want %v", row.ExpiresAt, now.Add(180*24*time.Hour))
	}
	if n, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM api_tokens WHERE id = ? OR token_hash = ?", token, token); err != nil || n != 0 {
		t.Errorf("plain token stored: %d, %v", n, err)
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	client := authClient(t)
	makeUser(t, client, "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")

	client.Travel(179 * 24 * time.Hour).WithToken(token).GetJSON("/api/test/me").AssertOK()
	client.TravelBack()
	assertError(t, client.Travel(181*24*time.Hour).WithToken(token).GetJSON("/api/test/me"), http.StatusUnauthorized, "unauthorized")
}

func TestInactiveUserTokenRejected(t *testing.T) {
	client := authClient(t)
	user := makeUser(t, client, "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")

	client.WithToken(token).GetJSON("/api/test/me").AssertOK()
	deactivate(t, client, &user)
	assertError(t, client.WithToken(token).GetJSON("/api/test/me"), http.StatusUnauthorized, "unauthorized")
}

func TestTokenLastUsedAtTouchedAtMostHourly(t *testing.T) {
	client := authClient(t)
	t0 := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC)
	client.TravelTo(t0)
	makeUser(t, client, "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")
	lastUsed := func() time.Time {
		t.Helper()
		row, err := model.Query[models.APIToken]().First(client.Context())
		if err != nil || row.LastUsedAt == nil {
			t.Fatalf("token = %+v, %v", row, err)
		}

		return *row.LastUsedAt
	}

	client.WithToken(token).GetJSON("/api/test/me").AssertOK()
	if got := lastUsed(); !got.Equal(t0) {
		t.Errorf("first use: last_used_at = %v, want %v", got, t0)
	}
	client.TravelTo(t0.Add(59 * time.Minute)).WithToken(token).GetJSON("/api/test/me").AssertOK()
	if got := lastUsed(); !got.Equal(t0) {
		t.Errorf("within the hour: last_used_at = %v, want %v", got, t0)
	}
	t1 := t0.Add(61 * time.Minute)
	client.TravelTo(t1).WithToken(token).GetJSON("/api/test/me").AssertOK()
	if got := lastUsed(); !got.Equal(t1) {
		t.Errorf("after the hour: last_used_at = %v, want %v", got, t1)
	}
}

func TestChangePasswordRevokesOtherTokensKeepsCurrent(t *testing.T) {
	client := authClient(t)
	makeUser(t, client, "sari", "pw123456")
	stranger := makeUser(t, client, "joko", "pw123456")
	phone := login(t, client, "sari", "pw123456")
	tablet := login(t, client, "sari", "pw123456")
	strangerToken := login(t, client, "joko", "pw123456")
	browser := client.NewBrowser()
	webLogin(browser, "sari", "pw123456").AssertAuthenticated()
	browser.GetJSON("/test/me-web").AssertOK()

	client.WithToken(phone).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "pw123456", "newPassword": "baru12345"}).AssertStatus(http.StatusNoContent)

	client.WithToken(phone).GetJSON("/api/test/me").AssertOK()
	assertError(t, client.WithToken(tablet).GetJSON("/api/test/me"), http.StatusUnauthorized, "unauthorized")
	client.WithToken(strangerToken).GetJSON("/api/test/me").AssertOK().AssertJSON(map[string]string{"id": stranger.ID})
	// The new hash logs the user's web sessions out too.
	browser.GetJSON("/test/me-web").AssertStatus(http.StatusUnauthorized)
	if n, err := db.SelectOne[int64](client.Context(), "SELECT COUNT(*) FROM api_tokens"); err != nil || n != 2 {
		t.Errorf("tokens left = %d, %v", n, err)
	}
}

func TestRevokeAllRevokesOnlyThatUser(t *testing.T) {
	client := authClient(t)
	user := makeUser(t, client, "sari", "pw123456")
	other := makeUser(t, client, "joko", "pw123456")
	ctx := client.Context()
	a, err := apitokens.Issue(ctx, &user)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := apitokens.Issue(ctx, &user)
	c, _ := apitokens.Issue(ctx, &other)
	if a == b {
		t.Fatal("tokens are not random")
	}

	if err := apitokens.RevokeAll(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	client.WithToken(a).GetJSON("/api/test/me").AssertStatus(http.StatusUnauthorized)
	client.WithToken(b).GetJSON("/api/test/me").AssertStatus(http.StatusUnauthorized)
	client.WithToken(c).GetJSON("/api/test/me").AssertOK()
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "rahasia123")
	gone := makeUser(t, client, "gone", "rahasia123")
	deactivate(t, client, &gone)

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
	user := makeUser(t, client, "budi", "pw123456")
	token := login(t, client, "budi", "pw123456")
	probe := map[string]string{"oldPassword": "pw123456", "newPassword": "apapun123"}

	client.WithToken(token).PostJSON("/api/auth/change-password", probe).AssertStatus(http.StatusNoContent)
	deactivate(t, client, &user)
	assertError(t, client.WithToken(token).PostJSON("/api/auth/change-password", probe), http.StatusUnauthorized, "unauthorized")
}

func TestChangePasswordThenLoginWithNew(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "sari", "pw123456")
	token := login(t, client, "sari", "pw123456")

	res := client.WithToken(token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "pw123456", "newPassword": "baru12345"}).AssertStatus(http.StatusNoContent)
	if res.Body != "" {
		t.Errorf("204 body = %q", res.Body)
	}
	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": "sari", "password": "pw123456"}), http.StatusUnauthorized, "invalid")
	login(t, client, "sari", "baru12345")
}

func TestChangePasswordStoresBcrypt(t *testing.T) {
	client := tests.New(t)
	user := makeUser(t, client, "sari", "pw123456")
	token := login(t, client, "sari", "pw123456")

	client.WithToken(token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "pw123456", "newPassword": "baru12345"}).AssertStatus(http.StatusNoContent)
	stored, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("baru12345", stored.Password) || stored.Password[:2] != "$2" {
		t.Errorf("stored hash %q is not bcrypt of the new password", stored.Password)
	}
}

func TestChangePasswordValidation(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "caca", "pw123456")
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
	makeUser(t, client, "admin", "  spaced pw  ")

	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": " admin", "password": "  spaced pw  "}), http.StatusUnauthorized, "invalid")
	assertError(t, client.PostJSON("/api/auth/login", map[string]string{"username": "admin", "password": "spaced pw"}), http.StatusUnauthorized, "invalid")
	token := login(t, client, "admin", "  spaced pw  ")
	// A new password of 8 spaces is 8 chars to zod; it must not be trimmed to empty.
	client.WithToken(token).PostJSON("/api/auth/change-password", map[string]string{"oldPassword": "  spaced pw  ", "newPassword": "        "}).AssertStatus(http.StatusNoContent)
	login(t, client, "admin", "        ")
}

func TestMalformedBodies(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "caca", "pw123456")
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

// The API login shares the web login's throttle: five failures a minute per
// username and IP, then 429 even for the right password.
func TestAPILoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	makeUser(t, client, "admin", "pw123456")
	apiLogin := func(c *laraveltest.Client, username, password string) *webtest.Response {
		return c.PostJSON("/api/auth/login", map[string]string{"username": username, "password": password})
	}

	for range 5 {
		assertError(t, apiLogin(client, "admin", "wrong"), http.StatusUnauthorized, "invalid")
	}
	assertError(t, apiLogin(client, "Admin", "pw123456"), http.StatusTooManyRequests, "too many attempts, try again in a minute")
	// The web form counts against the same key.
	attempt(client, "admin", "pw123456").AssertInvalidMessage("username", "Too many sign-in attempts. Try again in a minute.")
	// Another IP is not held back.
	apiLogin(client.NewBrowser().WithIP("203.0.113.7"), "admin", "pw123456").AssertOK()

	client.Travel(2 * time.Minute)
	apiLogin(client, "admin", "pw123456").AssertOK()
	// A success clears the count.
	for range 4 {
		apiLogin(client, "admin", "wrong").AssertStatus(http.StatusUnauthorized)
	}
	apiLogin(client, "admin", "pw123456").AssertOK()
	for range 4 {
		apiLogin(client, "admin", "wrong").AssertStatus(http.StatusUnauthorized)
	}
	apiLogin(client, "admin", "pw123456").AssertOK()
}
