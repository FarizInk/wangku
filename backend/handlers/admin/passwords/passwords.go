// Package passwords serves the admin's password reset of an account.
package passwords

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/apitokens"
	"app/handlers/admin"
	"app/models"
)

// newPassword is the reset form, posted as JSON by the Inertia client.
type newPassword struct {
	Password string `json:"password"`
}

// Update sets a new password and revokes the user's Android tokens. The new
// hash logs the user out of every web session, except that an admin
// resetting their own password stays signed in on this device. An unknown
// ID changes nothing, as in Bun.
func Update(r *web.Request) *web.Response {
	user, err := model.Find[models.User](r, r.PathValue("id"))
	if db.IsNotFound(err) {
		inertia.Flash(r, "toast", "Password reset.")

		return web.Redirect("/admin/users")
	}
	if err != nil {
		return web.Fail(err)
	}
	in, err := r.Bind[newPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if admin.TooShort(in.Password) {
		return web.Invalid("password", admin.ShortPassword)
	}
	err = setPassword(r, &user, in.Password)
	if errors.Is(err, hash.ErrTooLong) {
		return web.Invalid("password", hash.ErrTooLong.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := apitokens.RevokeAll(r, user.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Password reset.")

	return web.Redirect("/admin/users")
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
