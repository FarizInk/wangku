package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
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
	"app/database/seeders"
	"app/models"
	"app/tests"
)

// authClient adds test-only routes: GET /api/test/me behind the bearer
// guard, and a web login (POST /test/login, auth.Attempt) with GET
// /test/me-web behind auth.Authenticate. The real login page is Task 9.
func authClient(t *testing.T, extra ...laraveltest.Option) *laraveltest.Client {
	return tests.New(t, append([]laraveltest.Option{authOption()}, extra...)...)
}

// authOption adds authClient's test-only routes to any client.
func authOption() laraveltest.Option {
	return laraveltest.OptionFunc(func(t testing.TB, o *laravel.Options) {
		appWeb, appAPI := o.Routes.Web, o.Routes.API
		o.Routes.API = func(route *routing.Router, cfg *config.Config) {
			route.Middleware(auth.Via(apitokens.User)).Get("/test/me", me)
			appAPI(route, cfg)
		}
		o.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			route.Post("/test/login", func(r *web.Request) *web.Response {
				if err := auth.Attempt(r, r.FormValue("username"), r.FormValue("password"), false); err != nil {
					return web.Fail(err)
				}

				return web.NoContent()
			})
			route.Middleware(auth.Authenticate{}).Get("/test/me-web", me)
			appWeb(route, cfg)
		}
	})
}

func me(r *web.Request) *web.Response {
	return web.JSON(map[string]string{"id": models.CurrentUser(r).ID})
}

func webLogin(client *laraveltest.Client, username, password string) *webtest.Response {
	return client.Post("/test/login", url.Values{"username": {username}, "password": {password}})
}

func TestWebSessionLoginAndInactiveUserLoggedOut(t *testing.T) {
	client := authClient(t)
	user := client.Create(factories.User)

	res := webLogin(client, user.Username, "password").AssertStatus(http.StatusNoContent).AssertAuthenticatedAs(&user)
	c := sessionCookie(t, res.Header)
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("session cookie = %+v", c)
	}
	if c.Value == "" || strings.Contains(c.Value, user.ID) {
		t.Errorf("session cookie value %q is not an encrypted session ID", c.Value)
	}
	client.GetJSON("/test/me-web").AssertOK().AssertJSON(map[string]string{"id": user.ID})

	deactivate(t, client, &user)
	client.GetJSON("/test/me-web").AssertStatus(http.StatusUnauthorized)
	// A browser visit is sent to the login page.
	client.Get("/test/me-web").AssertRedirect("/login")

	// An inactive user cannot log in.
	client.NewBrowser().Post("/test/login", url.Values{"username": {user.Username}, "password": {"password"}}).AssertGuest()
	inactive := client.Create(factories.User.State(factories.Inactive))
	webLogin(client.NewBrowser(), inactive.Username, "password").AssertGuest()
}

func TestWebSessionsUseTheDatabaseDriver(t *testing.T) {
	client := authClient(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	user := client.Create(factories.User)

	webLogin(client, user.Username, "password").AssertStatus(http.StatusNoContent)
	client.GetJSON("/test/me-web").AssertOK()
	if n, err := db.SelectOne[int64](client.Context(), "SELECT COUNT(*) FROM sessions WHERE user_id = ?", user.ID); err != nil || n != 1 {
		t.Errorf("sessions rows for user = %d, %v", n, err)
	}
}

// sessionCookie returns the wangku_session Set-Cookie.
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

func TestUserActiveDefaultsToTrue(t *testing.T) {
	client := tests.New(t)
	user := models.User{Username: "plain", Password: "x", Role: "user"}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	if !user.IsActive() {
		t.Errorf("user created without Active is inactive: %+v", user)
	}
	if inactive := client.Create(factories.User.State(factories.Inactive)); inactive.IsActive() {
		t.Error("Inactive factory state made an active user")
	}
}

func TestPasswordsUsedByTheSeederVerify(t *testing.T) {
	var out strings.Builder
	prev := seeders.Out
	seeders.Out = &out
	t.Cleanup(func() { seeders.Out = prev })

	client := tests.New(t)
	ctx := client.Context()
	if err := seeders.Bootstrap(ctx); err != nil {
		t.Fatal(err)
	}
	row, err := model.Query[models.User]().WhereEq("username", "admin").First(ctx)
	if err != nil || row.Role != "admin" || !row.IsActive() {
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
	if !strings.HasPrefix(row.Password, "$2") || !hash.Check(password, row.Password) {
		t.Errorf("printed password does not verify against bcrypt hash %q", row.Password)
	}
}

func TestSeederIsIdempotentAndSeedsCategories(t *testing.T) {
	var out strings.Builder
	prev := seeders.Out
	seeders.Out = &out
	t.Cleanup(func() { seeders.Out = prev })

	client := tests.New(t)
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
