package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Placeholder until the real login page is ported (Task 9); scripts/rss.sh
	// drives it to measure memory.
	route.View("/login", "login", nil).Name("login")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
