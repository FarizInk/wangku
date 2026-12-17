package bootstrap

import (
	"context"
	"html/template"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/apierr"
	"app/calendar"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/rupiah"
	"app/services"
	"app/uploads"
)

func Options() laravel.Options {
	// Read in Configure, which runs before Middleware; local to this app so
	// test clients with different environments don't share it.
	var proxies []string

	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		// Guests on any /api route get Bun's {"error":"unauthorized"}.
		Errors: web.Errors{Render: apierr.Render},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// The TLS reverse proxy: r.IP() and the https scheme come from its
			// X-Forwarded-* headers only when it is listed here.
			m.Proxies = proxies
			m.Web.Append(auth.Session[models.User]{Username: "username"})
			m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})
			// Bun never trims or nulls JSON input (handlers trim explicitly where
			// it mattered), so drop both global input transforms.
			m.Remove(middleware.TrimStrings{}, middleware.ConvertEmptyStrings{})
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			configure(cfg, env)
			proxies = env.List("TRUSTED_PROXIES")
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Views: resources.Views,
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{"rupiah": rupiah.Format, "tanggalLabel": calendar.DayLabel}
		},
		// Bun titled pages "<title> · Wangku" whatever APP_NAME says.
		Head: head.Config{Defaults: head.Head{TitleTemplate: "%s · Wangku"}},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// configure keeps receipt photos in DATA_DIR/uploads; the local disk creates
// the directory on first write, so a fresh DATA_DIR works.
func configure(cfg *config.Config, env *config.Env) {
	cfg.Filesystems.Disks[uploads.DiskName] = config.LocalDisk{Root: filepath.Join(env.String("DATA_DIR", "./data"), "uploads")}
}
