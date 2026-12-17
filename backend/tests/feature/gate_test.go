package feature_test

// Capability gate: proves Laravel Go serves what Wangku's clients need. The
// routes and the "gate" view live here, not in the application.

import (
	"io/fs"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/tests"
)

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
	client.Get("/login").AssertOK().AssertInertia("Login")
}

// gateClient runs the application, plus the gate routes and view, on a
// migrated in-memory database. Debug is off, as in production, so views come from
// the Views option (the binary) instead of resources/views on disk.
func gateClient(t *testing.T, extra ...laraveltest.Option) *laraveltest.Client {
	opts := append([]laraveltest.Option{laraveltest.Env(map[string]string{"APP_DEBUG": "false"}), laraveltest.OptionFunc(func(t testing.TB, o *laravel.Options) {
		appWeb, appAPI := o.Routes.Web, o.Routes.API
		o.Routes.API = func(route *routing.Router, cfg *config.Config) {
			route.Get("/gate/null", nullAndISO)
			appAPI(route, cfg)
		}
		o.Routes.Web = func(route *routing.Router, cfg *config.Config) {
			route.Get("/gate/view", func(r *web.Request) *web.Response {
				return web.View("gate", map[string]string{"Name": "Halo", "Amount": "Rp 25.000"})
			})
			appWeb(route, cfg)
		}
		o.Views = withGateView(t, o.Views)
	})}, extra...)

	return tests.New(t, opts...)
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
