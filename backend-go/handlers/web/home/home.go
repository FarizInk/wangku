// Package home serves "/": the public landing for guests, the app's home for
// signed-in users.
package home

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Landing is the data of the landing view.
type Landing struct {
	APKAvailable bool
}

func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) == nil {
		apk, err := model.Query[models.Setting]().WhereEq("key", "apk_filename").Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		return web.View("landing", Landing{APKAvailable: apk})
	}

	return web.View("home", nil)
}
