package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/photos"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Placeholder until the real login page is ported (Task 9); scripts/rss.sh
	// drives it to measure memory.
	route.View("/login", "login", nil).Name("login")

	route.Get("/healthz", func(*web.Request) *web.Response {
		return web.JSON(map[string]bool{"ok": true})
	})

	// Bearer (Android) or session (web): on the web group so auth.Session
	// has loaded the session's user before the guard runs.
	route.Middleware(auth.Via(apitokens.UserOrSession)).Get("/photo/{id}", photos.Show)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
