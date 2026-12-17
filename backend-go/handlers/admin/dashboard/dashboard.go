// Package dashboard serves GET /admin: the 30-day activity overview.
package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/clock"
	"app/handlers/admin"
	"app/models"
)

// Page is the data of the admin.dashboard view.
type Page struct {
	Shell        admin.Shell
	Users        int
	Transactions int
	Scans        int
}

func Show(r *web.Request) *web.Response {
	since := date.Now(r).UTC().AddDate(0, 0, -30)
	users, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	// Transaction timestamps are the clients' ISO strings, compared as such.
	txs, err := model.Query[models.Transaction]().WhereEq("deleted", false).
		WhereGt("updated_at", since.Format(clock.Layout)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	scans, err := model.Query[models.Photo]().WhereGt("created_at", since).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("admin.dashboard", Page{
		Shell:        admin.NewShell(r, "home", "Admin panel", "Manage Wangku from one place."),
		Users:        users,
		Transactions: txs,
		Scans:        scans,
	})
}
