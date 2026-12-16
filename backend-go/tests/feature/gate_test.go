package feature_test

// Capability gate: proves Laravel Go serves what Wangku's clients need. The
// routes and the "gate" view live here, not in the application.

import (
	"context"
	"io/fs"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/sessions"
	"app/tests"
)

func TestGateBearerGuardFromSessionsTable(t *testing.T) {
	client := gateClient(t)
	token := seedSession(t, client.Context(), "u1")

	client.WithToken(token).GetJSON("/api/gate/me").AssertOK().AssertJSON(map[string]string{"id": "u1", "username": "u1-name"})
	client.WithToken("nope").GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
	client.GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
}

func TestGatePlainCookieGuard(t *testing.T) {
	client := gateClient(t)
	token := seedSession(t, client.Context(), "u1")

	client.WithCookie("wangku_session", token).GetJSON("/gate/web-me").AssertOK().AssertJSON(map[string]string{"id": "u1"})

	// WithCookie skips the cookie middleware; SetCookie goes through it the
	// way a browser does.
	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", token)
	browser.GetJSON("/gate/web-me").AssertOK().AssertJSON(map[string]string{"id": "u1"})

	stranger := client.NewBrowser()
	stranger.SetCookie("wangku_session", "unknown")
	stranger.GetJSON("/gate/web-me").AssertStatus(http.StatusUnauthorized)
}

func TestGateNullKeysAndISO(t *testing.T) {
	client := gateClient(t)

	res := client.TravelTo(time.Date(2026, 12, 15, 1, 2, 3, 4_000_000, time.UTC)).GetJSON("/api/gate/null").AssertOK()

	if want := `{"title":null,"serverTime":"2026-12-15T01:02:03.004Z"}`; res.Body != want {
		t.Errorf("body = %s, want %s", res.Body, want)
	}
}

func TestGateViewRendersAndStaticServed(t *testing.T) {
	client := gateClient(t)

	client.Get("/gate/view").AssertOK().AssertViewIs("gate").AssertSee("Halo, Rp 25.000")
	client.Get("/app.css").AssertOK().AssertHeader("Content-Type", "text/css; charset=utf-8")
	client.Get("/login").AssertOK().AssertSee("/app.css")
}

// gateClient runs the application, plus the gate routes and view, on a
// migrated in-memory database. Debug is off, as in production, so views come from
// the Views option (the binary) instead of resources/views on disk.
func gateClient(t *testing.T, extra ...laraveltest.Option) *laraveltest.Client {
	opts := append([]laraveltest.Option{laraveltest.Env(map[string]string{"APP_DEBUG": "false"}), laraveltest.OptionFunc(func(t testing.TB, o *laravel.Options) {
		appWeb, appAPI := o.Routes.Web, o.Routes.API
		o.Routes.API = func(route *routing.Router, cfg *config.Config) {
			route.Middleware(auth.Via(sessions.Bearer)).Get("/gate/me", me)
			route.Middleware(auth.Via(sessions.BearerOrCookie)).Get("/gate/either", me)
			route.Get("/gate/null", nullAndISO)
			appAPI(route, cfg)
		}
		o.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			route.Middleware(auth.Via(sessions.Cookie)).Get("/gate/web-me", me)
			route.Middleware(auth.Via(sessions.BearerOrCookie)).Get("/gate/either", me)
			route.Get("/gate/login", func(r *web.Request) *web.Response {
				return sessions.SetCookie(web.Text("ok"), r, "tok")
			})
			route.Get("/gate/logout", func(r *web.Request) *web.Response {
				return sessions.ClearCookie(web.Text("bye"), r)
			})
			route.Get("/gate/view", func(r *web.Request) *web.Response {
				return web.View("gate", map[string]string{"Name": "Halo", "Amount": "Rp 25.000"})
			})
			appWeb(route, cfg)
		}
		o.Views = withGateView(t, o.Views)
	})}, extra...)

	return tests.New(t, opts...)
}

func me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return web.JSON(map[string]string{"id": user.ID, "username": user.Username})
}

func nullAndISO(r *web.Request) *web.Response {
	return web.JSON(struct {
		Title      *string `json:"title"`
		ServerTime string  `json:"serverTime"`
	}{nil, date.Now(r).UTC().Format("2006-01-02T15:04:05.000Z")})
}

func withGateView(t testing.TB, views fs.FS) fs.FS {
	layered := fstest.MapFS{"gate.html": {Data: []byte(`<p>{{.Name}}, {{.Amount}}</p>`)}}
	err := fs.WalkDir(views, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(views, path)
		layered[path] = &fstest.MapFile{Data: data}

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return layered
}

func seedUser(t *testing.T, ctx context.Context, id string) {
	t.Helper()
	if err := model.Create(ctx, &models.User{ID: id, Username: id + "-name", Password: "x", Role: "user", Active: true}); err != nil {
		t.Fatal(err)
	}
}

// seedSession creates userID and a token for it, and returns the token.
func seedSession(t *testing.T, ctx context.Context, userID string) string {
	t.Helper()
	seedUser(t, ctx, userID)
	token, err := sessions.Create(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}

	return token
}
