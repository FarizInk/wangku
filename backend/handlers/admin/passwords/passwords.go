// Package passwords serves the admin's password reset of an account.
package passwords

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/admin"
	"app/models"
)

// Update sets a new password and revokes the user's Android tokens. The new
// hash logs the user out of every web session, except that an admin
// resetting their own password stays signed in on this device. An unknown
// ID changes nothing, as in Bun.
func Update(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, r.PathValue("id"))
	if db.IsNotFound(err) {
		return web.Redirect("/admin/users?ok=password-direset")
	}
	if err != nil {
		return web.Fail(err)
	}
	err = setPassword(r, &user, r.FormValue("password"))
	if errors.Is(err, hash.ErrTooLong) {
		return admin.Failed(hash.ErrTooLong.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := apitokens.RevokeAll(r, user.ID); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/users?ok=password-direset")
}

func setPassword(r *web.Request, user *models.User, password string) error {
	if user.ID == models.CurrentUser(r).ID {
		return auth.UpdatePassword(r, password)
	}
	hashed, err := hash.Make(r, password)
	if err != nil {
		return err
	}

	return model.Update(r, user, db.Values{"password": hashed})
}
