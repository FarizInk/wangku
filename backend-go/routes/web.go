package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/photos"
	"app/handlers/web/home"
	"app/handlers/web/login"
	"app/handlers/web/rekap"
	"app/handlers/web/scan"
	"app/handlers/web/trx"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Uptime probes get no session and no cookies: with the database driver
	// every hit would otherwise write a sessions row.
	route.Get("/healthz", func(*web.Request) *web.Response {
		return web.JSON(map[string]bool{"ok": true})
	}).Without(middleware.EncryptCookies{}, middleware.StartSession{}, middleware.ValidateCSRFToken{}, auth.Session[models.User]{})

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
		// limit sits above it so they reach the handler at all.
		route.Post("/scan-upload", scan.Store).Limits(web.Limits{Uploads: 32 << 20})

		route.Get("/rekap", rekap.Show)
	})

	// Bearer (Android) or session (web): on the web group so auth.Session
	// has loaded the session's user before the guard runs. Thumbnail GETs
	// also record /photo/… as the session's previous URL; that is harmless
	// because web.Back prefers the Referer header, which browsers send on
	// every same-origin form post (the app sets no Referrer-Policy).
	route.Middleware(auth.Via(apitokens.UserOrSession)).Get("/photo/{id}", photos.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
