package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/clock"
	"app/database/seeders"
	"app/passwords"
	"app/sessions"
	"app/tests"
	"app/tests/fixtures"
)

// A token and an expiry exactly as Bun's createSession wrote them.
const (
	bunToken   = "3f2b8c1e4d5a4b6c8d9e0f1a2b3c4d5e6f708192a3b4c5d6e7f8091a2b3c4d5e"
	bunExpires = "2099-06-01T12:00:00.000Z"
)

func insertSession(t *testing.T, client *laraveltest.Client, userID, token, expires string) {
	t.Helper()
	if _, err := db.Exec(client.Context(), "INSERT INTO sessions (id, user_id, created_at, expires_at) VALUES (?, ?, '2026-01-01T00:00:00.000Z', ?)",
		token, userID, expires); err != nil {
		t.Fatal(err)
	}
}

func TestBunIssuedBearerTokenStillAuthenticates(t *testing.T) {
	client := gateClient(t)
	seedUser(t, client.Context(), "u1")
	insertSession(t, client, "u1", bunToken, bunExpires)

	client.WithToken(bunToken).GetJSON("/api/gate/me").AssertOK().AssertJSON(map[string]string{"id": "u1", "username": "u1-name"})
	client.WithToken(bunToken).GetJSON("/api/gate/either").AssertOK()
	client.WithToken("other").GetJSON("/api/gate/either").AssertStatus(http.StatusUnauthorized)
}

func TestPlainBunCookieStillAuthenticates(t *testing.T) {
	client := gateClient(t)
	seedUser(t, client.Context(), "u1")
	insertSession(t, client, "u1", bunToken, bunExpires)

	// SetCookie sends the raw value through EncryptCookies, as a browser
	// holding a cookie Bun issued would.
	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", bunToken)
	browser.GetJSON("/gate/web-me").AssertOK().AssertJSON(map[string]string{"id": "u1"})
	browser.GetJSON("/gate/either").AssertOK()
}

func TestBearerTakesPrecedenceOverCookie(t *testing.T) {
	client := gateClient(t)
	seedUser(t, client.Context(), "u1")
	insertSession(t, client, "u1", bunToken, bunExpires)

	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", "garbage")
	browser.WithToken(bunToken).GetJSON("/gate/either").AssertOK()
	browser.GetJSON("/gate/either").AssertStatus(http.StatusUnauthorized)
}

func TestExpiredAndInactiveRejected(t *testing.T) {
	client := gateClient(t)
	ctx := client.Context()

	seedUser(t, ctx, "u1")
	token, err := sessions.Create(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 64 {
		t.Errorf("token %q is not 64 chars", token)
	}
	client.WithToken(token).GetJSON("/api/gate/me").AssertOK()

	// Inside 180 days still valid; past it, rejected.
	client.Travel(179 * 24 * time.Hour).WithToken(token).GetJSON("/api/gate/me").AssertOK()
	client.TravelBack()
	client.Travel(181 * 24 * time.Hour).WithToken(token).GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
	client.TravelBack()

	// Deactivated user.
	if _, err := db.Exec(ctx, "UPDATE users SET active = 0 WHERE id = 'u1'"); err != nil {
		t.Fatal(err)
	}
	client.WithToken(token).GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", token)
	browser.GetJSON("/gate/web-me").AssertStatus(http.StatusUnauthorized)
}

func TestSessionCreateFindDelete(t *testing.T) {
	client := gateClient(t)
	ctx := client.Context()
	seedUser(t, ctx, "u1")

	token, err := sessions.Create(ctx, "u1")
	if err != nil {
		t.Fatal(err)
	}
	user, err := sessions.Find(ctx, token)
	if err != nil || user.ID != "u1" {
		t.Fatalf("Find = %+v, %v", user, err)
	}
	row, err := db.SelectOne[struct{ CreatedAt, ExpiresAt string }](ctx, "SELECT created_at, expires_at FROM sessions WHERE id = ?", token)
	if err != nil || !clock.IsISOZ(row.CreatedAt) || !clock.IsISOZ(row.ExpiresAt) || row.ExpiresAt <= row.CreatedAt {
		t.Errorf("row %+v, %v", row, err)
	}
	if err := sessions.Delete(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Find(ctx, token); err == nil {
		t.Error("deleted session still found")
	}
	if err := sessions.Delete(ctx, "nope"); err != nil {
		t.Errorf("deleting unknown token: %v", err)
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	client := gateClient(t)

	c := sessionCookie(t, client.Get("/gate/login").AssertOK().Header)
	if c.Value != "tok" || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 2592000 || c.Secure {
		t.Errorf("login cookie = %+v", c)
	}

	out := sessionCookie(t, client.Get("/gate/logout").AssertOK().Header)
	if out.Value != "" || out.MaxAge >= 0 || out.Path != "/" || !out.HttpOnly || out.SameSite != http.SameSiteLaxMode {
		t.Errorf("logout cookie = %+v", out)
	}
}

func TestSessionCookieSecureInProduction(t *testing.T) {
	client := gateClient(t, laraveltest.Env(map[string]string{"APP_ENV": "production", "APP_DEBUG": "false", "APP_URL": "http://example.com"}))

	if c := sessionCookie(t, client.Get("/gate/login").AssertOK().Header); !c.Secure {
		t.Errorf("production cookie must be Secure: %+v", c)
	}
	if c := sessionCookie(t, client.Get("/gate/logout").AssertOK().Header); !c.Secure {
		t.Errorf("production clear cookie must be Secure: %+v", c)
	}
}

func TestInvalidBearerFallsThroughToCookie(t *testing.T) {
	client := gateClient(t)
	seedUser(t, client.Context(), "u1")
	insertSession(t, client, "u1", bunToken, bunExpires)

	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", bunToken)
	browser.WithToken("not-a-token").GetJSON("/gate/either").AssertOK().AssertJSON(map[string]string{"id": "u1", "username": "u1-name"})
}

// sessionCookie returns the wangku_session Set-Cookie alone, ignoring the
// framework's XSRF-TOKEN and wangku_web cookies.
func sessionCookie(t *testing.T, h http.Header) *http.Cookie {
	t.Helper()
	for _, line := range h.Values("Set-Cookie") {
		if !strings.HasPrefix(line, "wangku_session=") {
			continue
		}
		c, err := http.ParseSetCookie(line)
		if err != nil {
			t.Fatal(err)
		}

		return c
	}
	t.Fatalf("no wangku_session Set-Cookie in %v", h.Values("Set-Cookie"))

	return nil
}

func TestPasswordsUsedByTheSeederVerify(t *testing.T) {
	var out strings.Builder
	prev := seeders.Out
	seeders.Out = &out
	t.Cleanup(func() { seeders.Out = prev })

	client := tests.OnDatabase(t, fixtures.BunDB(t))
	ctx := client.Context()
	if err := seeders.Bootstrap(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := db.SelectOne[struct {
		Role, PasswordHash string
		Active             int
	}](ctx, "SELECT role, password_hash, active FROM users WHERE username = 'admin'")
	if err != nil || row.Role != "admin" || row.Active != 1 {
		t.Fatalf("admin = %+v, %v", row, err)
	}
	printed := out.String()
	fields := strings.Fields(printed)
	password := ""
	for i, f := range fields {
		if f == "password:" {
			password = fields[i+1]
		}
	}
	if len(password) != 8 {
		t.Fatalf("printed %q, password %q", printed, password)
	}
	if ok, err := passwords.Verify(password, row.PasswordHash); !ok || err != nil {
		t.Error("printed password does not verify")
	}
}

func TestSeederIsIdempotentAndSeedsCategories(t *testing.T) {
	var out strings.Builder
	prev := seeders.Out
	seeders.Out = &out
	t.Cleanup(func() { seeders.Out = prev })

	client := tests.OnDatabase(t, fixtures.BunDB(t))
	ctx := client.Context()
	for range 2 {
		if err := seeders.Bootstrap(ctx); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string) int64 {
		n, err := db.SelectOne[int64](ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count("SELECT COUNT(*) FROM users"); n != 1 {
		t.Errorf("users = %d", n)
	}
	if n := count("SELECT COUNT(*) FROM categories WHERE user_id IS NULL"); n != 11 {
		t.Errorf("global categories = %d", n)
	}
	if n := count("SELECT COUNT(*) FROM categories WHERE arah = 'out'"); n != 7 {
		t.Errorf("out categories = %d", n)
	}
	if n := count("SELECT COUNT(*) FROM categories WHERE arah = 'in'"); n != 4 {
		t.Errorf("in categories = %d", n)
	}
	if strings.Count(out.String(), "password:") != 1 {
		t.Errorf("password printed %d times", strings.Count(out.String(), "password:"))
	}
}
