package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/admin"
	"app/handlers/admin/activation"
	"app/handlers/admin/apk"
	"app/handlers/admin/dashboard"
	"app/handlers/admin/kategori"
	"app/handlers/admin/passwords"
	"app/handlers/admin/settings"
	"app/handlers/admin/users"
	"app/handlers/photos"
	"app/handlers/web/home"
	"app/handlers/web/login"
	"app/handlers/web/rekap"
	"app/handlers/web/scan"
	"app/handlers/web/trx"
	"app/handlers/web/unduh"
	"app/models"
	scanner "app/scan"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Uptime probes get no session and no cookies: with the database driver
	// every hit would otherwise write a sessions row.
	route.Get("/healthz", func(*web.Request) *web.Response {
		return web.JSON(map[string]bool{"ok": true})
	}).Without(middleware.EncryptCookies{}, middleware.StartSession{}, middleware.ValidateCSRFToken{}, auth.Session[models.User]{}, inertia.Middleware{})

	route.Get("/", home.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", login.Create).Name("login")
		route.Post("/login", login.Store)
	})
	route.Post("/logout", login.Destroy)

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/baru", trx.Create)
		route.Post("/trx", trx.Store)
		route.Get("/trx/{id}/edit", trx.Edit)
		route.Post("/trx/{id}", trx.Update)
		route.Post("/trx/{id}/delete", trx.Destroy)

		route.Get("/scan", scan.Create)
		// Photos up to 10 MB get Bun's message from the handler; the form
		// limit sits above it so they reach the handler at all. Two AI
		// attempts outlast the default 30 s timeout.
		route.Post("/scan-upload", scan.Store).Limits(web.Limits{Uploads: 32 << 20}).Timeout(scanner.RouteTimeout())

		route.Get("/rekap", rekap.Show)

		route.Get("/unduh", unduh.Show)
	})

	// Public, as in Bun: the landing page links it for guests.
	route.Get("/unduh/apk", unduh.Download)

	// Scoped to /admin only: statics and /unduh/apk never meet the guard.
	route.Prefix("/admin").Middleware(auth.Authenticate{}, admin.Only{}).Group(func(route *routing.Router) {
		route.Get("", dashboard.Show)

		route.Get("/users", users.Index)
		route.Post("/users", users.Store)
		route.Post("/users/{id}/reset-password", passwords.Update)
		route.Post("/users/{id}/enable", activation.Store)
		route.Post("/users/{id}/disable", activation.Destroy)

		route.Get("/kategori", kategori.Index)
		route.Post("/kategori", kategori.Store)
		route.Post("/kategori/{id}", kategori.Update)

		route.Get("/settings", settings.Edit)
		route.Post("/settings", settings.Update)

		route.Get("/apk", apk.Edit)
		// Bun took bodies up to its 128 MB default; an APK is a few MB.
		route.Post("/apk", apk.Store).Limits(web.Limits{Uploads: 128 << 20})
	})

	// Bearer (Android) or session (web): on the web group so auth.Session
	// has loaded the session's user before the guard runs. Thumbnail GETs
	// also record /photo/… as the session's previous URL; that is harmless
	// because web.Back prefers the Referer header, which browsers send on
	// every same-origin form post (the app sets no Referrer-Policy).
	//
	// Trade-off: a bearer request also starts a session, so each Android
	// thumbnail (Retrofit keeps no cookies) writes a sessions row and gets a
	// Set-Cookie. The rows are cleaned by the session lottery once they
	// expire. Skipping StartSession for bearer requests would mean replacing
	// the framework's web-group StartSession with a wrapper around its
	// private store; at ~20 users the rows are not worth that.
	route.Middleware(auth.Via(apitokens.UserOrSession)).Get("/photo/{id}", photos.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
