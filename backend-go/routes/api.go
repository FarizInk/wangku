package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	authapi "app/handlers/api/auth"
	"app/sessions"
)

// API registers the Android/REST routes (served under /api). Routes behind
// auth.Via(sessions.Bearer) answer guests 401 {"error":"unauthorized"} through
// apierr.Render, wired in bootstrap.
func API(route *routing.Router, cfg *config.Config) {
	route.Post("/auth/login", authapi.Login)

	route.Middleware(auth.Via(sessions.Bearer)).Group(func(route *routing.Router) {
		route.Post("/auth/change-password", authapi.ChangePassword)
	})
}
