package feature_test

// Capability gate: proves Laravel Go can serve Wangku's existing database and
// clients before any feature is ported. The routes and the "gate" view live
// here, not in the application.

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
	"app/sessions"
	"app/tests"
	"app/tests/fixtures"
)

func TestGateReadsBunSchemaWithStringKeysAndTimestamps(t *testing.T) {
	path := fixtures.BunDB(t)
	schemaBefore := schemaOf(t, path)
	client := tests.OnDatabase(t, path)
	ctx := client.Context()
	seedUser(t, ctx, "u1")
	if _, err := db.Exec(ctx, `INSERT INTO transactions
		(id, user_id, arah, tanggal, amount, title, source, created_at, updated_at)
		VALUES ('t1', 'u1', 'out', '2026-01-01', 3000000000, NULL, 'manual', '2025-12-31T23:59:59.123456Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}

	read, err := model.Find[models.Transaction](ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if read.Title != nil || read.Amount != 3000000000 || read.UpdatedAt != "2026-01-01T00:00:00Z" || read.CreatedAt != "2025-12-31T23:59:59.123456Z" {
		t.Errorf("read %+v", read)
	}

	title := "Kopi Susu Gula Aren — 2×"
	written := models.Transaction{
		ID: "t2", UserID: "u1", Arah: "out", Tanggal: "2026-01-01", Amount: 25000,
		Title: &title, Source: "manual",
		CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:00Z",
	}
	if err := model.Create(ctx, &written); err != nil {
		t.Fatal(err)
	}
	row, err := db.SelectOne[struct {
		Title     string
		CreatedAt string
		UpdatedAt string
	}](ctx, "SELECT title, created_at, updated_at FROM transactions WHERE id = 't2'")
	if err != nil {
		t.Fatal(err)
	}
	if row.Title != title || row.CreatedAt != "2026-01-01T00:00:00Z" || row.UpdatedAt != "2026-01-01T00:00:00Z" {
		t.Errorf("stored %+v", row)
	}

	if after := schemaOf(t, path); after != schemaBefore {
		t.Errorf("schema changed\nbefore:\n%s\nafter:\n%s", schemaBefore, after)
	}
}

func TestGateBearerGuardFromSessionsTable(t *testing.T) {
	client := gateClient(t)
	seedSession(t, client.Context(), "u1", "tok-123")

	client.WithToken("tok-123").GetJSON("/api/gate/me").AssertOK().AssertJSON(map[string]string{"id": "u1", "username": "u1-name"})
	client.WithToken("nope").GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
	client.GetJSON("/api/gate/me").AssertStatus(http.StatusUnauthorized)
}

func TestGatePlainCookieGuard(t *testing.T) {
	client := gateClient(t)
	seedSession(t, client.Context(), "u1", "sess-abc")

	client.WithCookie("wangku_session", "sess-abc").GetJSON("/gate/web-me").AssertOK().AssertJSON(map[string]string{"id": "u1"})

	// WithCookie skips the cookie middleware; SetCookie goes through it the
	// way a browser still holding Bun's plain (unencrypted) cookie does.
	browser := client.NewBrowser()
	browser.SetCookie("wangku_session", "sess-abc")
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

// gateClient runs the application, plus the gate routes and view, on a fresh
// copy of the Bun schema. Debug is off, as in production, so views come from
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

	return tests.OnDatabase(t, fixtures.BunDB(t), opts...)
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
	if _, err := db.Exec(ctx, `INSERT INTO users (id, username, password_hash, role, created_at, updated_at)
		VALUES (?, ?, 'x', 'user', '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`, id, id+"-name"); err != nil {
		t.Fatal(err)
	}
}

func seedSession(t *testing.T, ctx context.Context, userID, sessionID string) {
	t.Helper()
	seedUser(t, ctx, userID)
	if _, err := db.Exec(ctx, `INSERT INTO sessions (id, user_id, created_at, expires_at)
		VALUES (?, ?, '2026-01-01T00:00:00.000Z', '2099-01-01T00:00:00.000Z')`, sessionID, userID); err != nil {
		t.Fatal(err)
	}
}

// schemaOf returns every table's and index's SQL plus the transactions
// columns, read straight from the file with its own connection.
func schemaOf(t *testing.T, path string) string {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite://" + path}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	var out strings.Builder
	for _, query := range []string{
		"SELECT type, name, sql FROM sqlite_master ORDER BY name",
		"SELECT cid, name, type, \"notnull\", dflt_value, pk FROM pragma_table_info('transactions')",
	} {
		rows, err := conn.Pool().QueryContext(t.Context(), query)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			values := make([]any, len(cols))
			pointers := make([]any, len(cols))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				t.Fatal(err)
			}
			for _, v := range values {
				fmt.Fprintf(&out, "%v | ", v)
			}
			out.WriteString("\n")
		}
		rows.Close()
	}

	return out.String()
}
