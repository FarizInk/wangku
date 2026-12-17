// Package activation serves activating and deactivating an account.
package activation

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/apitokens"
	"app/models"
)

// Store activates the account.
func Store(r *web.Request) *web.Response {
	if err := setActive(r, true); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User activated.")

	return web.Redirect("/admin/users")
}

// Destroy deactivates the account and revokes its Android tokens; its web
// session ends on the next request, since models.Users finds active users
// only. Its data stays.
func Destroy(r *web.Request) *web.Response {
	if err := setActive(r, false); err != nil {
		return web.Fail(err)
	}
	if err := apitokens.RevokeAll(r, r.PathValue("id")); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "User deactivated.")

	return web.Redirect("/admin/users")
}

func setActive(r *web.Request, active bool) error {
	_, err := model.Query[models.User]().WhereEq("id", r.PathValue("id")).Update(r, map[string]any{"active": active})

	return err
}
