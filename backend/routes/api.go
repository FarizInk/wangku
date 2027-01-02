package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apiinput"
	"app/apitokens"
	authapi "app/handlers/api/auth"
	categoriesapi "app/handlers/api/categories"
	dompetapi "app/handlers/api/dompet"
	scanapi "app/handlers/api/scan"
	syncapi "app/handlers/api/sync"
	transactionsapi "app/handlers/api/transactions"
	versionapi "app/handlers/api/version"
	"app/scan"
	"app/version"
)

// API registers the Android/REST routes (served under /api). Routes behind
// auth.Via(apitokens.User) answer guests 401 {"error":"unauthorized"} through
// apierr.Render, wired in bootstrap. A malformed JSON body reaches handlers
// as null (apiinput.LenientJSON), as Bun's handlers saw it. An app older than
// version.MinAndroid gets 426 everywhere but /api/version, the one route it
// needs to learn that.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", versionapi.Show)

	route.Middleware(version.Gate{}, apiinput.LenientJSON{}).Group(func(route *routing.Router) {
		route.Post("/auth/login", authapi.Login)

		route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
			route.Post("/auth/change-password", authapi.ChangePassword)

			route.Get("/transactions", transactionsapi.Index)
			route.Post("/transactions", transactionsapi.Store)
			route.Get("/transactions/{id}", transactionsapi.Show)
			route.Delete("/transactions/{id}", transactionsapi.Destroy)

			route.Get("/categories", categoriesapi.Index)
			route.Post("/categories", categoriesapi.Store)

			route.Get("/dompet", dompetapi.Index)

			// Photos up to 10 MB get Bun's 400 from the handler; the form
			// limit sits above it so they reach the handler at all. Two AI
			// attempts outlast the default 30 s timeout.
			route.Post("/scan", scanapi.Store).Limits(web.Limits{Uploads: 32 << 20}).Timeout(scan.RouteTimeout())

			route.Get("/sync/pull", syncapi.Pull)
			// A batch of 500 operations has far more than the default 1000
			// JSON fields and can outgrow 2 MiB with receipt items.
			route.Post("/sync/push", syncapi.Push).Limits(web.Limits{Body: 8 << 20, Fields: 200_000})
		})
	})
}
