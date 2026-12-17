// Package dashboard serves GET /admin: the 30-day activity overview.
package dashboard

import (
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/clock"
	"app/models"
)

// Props are the Admin/Dashboard page's props: the counts of the last 30 days
// (users is every account).
type Props struct {
	Users        int `json:"users"`
	Transactions int `json:"transactions"`
	Scans        int `json:"scans"`
}

// Component names the page file.
func (Props) Component() string { return "Admin/Dashboard" }

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Admin"})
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

	return inertia.RenderPage(Props{Users: users, Transactions: txs, Scans: scans})
}
