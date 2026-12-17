// Package admin holds what the admin panel's pages share: the guard.
package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Only lets admins through and answers everyone else 403. It runs on the
// /admin group only, behind auth.Authenticate, so statics and the public APK
// download never meet it.
type Only struct{}

func (Only) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.Administer()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
