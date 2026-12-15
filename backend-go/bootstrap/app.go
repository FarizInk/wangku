package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/apierr"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		// Guests on any /api route get Bun's {"error":"unauthorized"}.
		Errors: web.Errors{Render: apierr.Render},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Bun issued wangku_session as a plain session ID; browsers still
			// hold those cookies, so it must stay unencrypted.
			m.Replace(middleware.EncryptCookies{Except: []string{"wangku_session"}})
			// Bun never trimmed credentials; " admin" must stay a different
			// username, and passwords keep their exact bytes.
			m.Replace(middleware.TrimStrings{Except: []string{"username", "password", "oldPassword", "newPassword"}})
		},
		Views: resources.Views,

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
