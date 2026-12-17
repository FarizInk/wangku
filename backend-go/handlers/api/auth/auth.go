// Package auth serves the Android client's login and change-password
// endpoints, with the same bodies and status codes as the Bun backend.
package auth

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/apierr"
	"app/apitokens"
	"app/loginthrottle"
	"app/models"
)

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login exchanges username + password for a bearer token. /api has no
// session, so it validates the credentials without logging anyone in. It
// shares the web login's throttle, so the API is no way around it.
func Login(r *web.Request) *web.Response {
	in, err := r.Bind[loginInput]()
	key := loginthrottle.Key(r, in.Username)
	tooMany, terr := loginthrottle.TooMany(r, key)
	if terr != nil {
		return web.Fail(terr)
	}
	if tooMany {
		return apierr.JSON(http.StatusTooManyRequests, "too many attempts, try again in a minute")
	}

	var user *models.User
	if err == nil && in.Username != "" && in.Password != "" {
		if user, err = auth.Validate[models.User](r, in.Username, in.Password); err != nil {
			return web.Fail(err)
		}
	}
	if user == nil {
		if err := loginthrottle.Failed(r, key); err != nil {
			return web.Fail(err)
		}

		return apierr.JSON(http.StatusUnauthorized, "invalid")
	}
	if err := loginthrottle.Succeeded(r, key); err != nil {
		return web.Fail(err)
	}

	token, err := apitokens.Issue(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token": token,
		"user":  map[string]string{"id": user.ID, "username": user.Username, "role": user.Role},
	})
}

type changePasswordInput struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

const invalidChange = "oldPassword/newPassword invalid (new must be ≥ 8 chars)"

// ChangePassword replaces the signed-in user's password after checking the
// current one, then revokes the user's other tokens; the new hash logs their
// web sessions out. Runs behind the bearer guard.
func ChangePassword(r *web.Request) *web.Response {
	in, err := r.Bind[changePasswordInput]()
	// zod counts UTF-16 code units; Go's len counts bytes, so count runes
	// (identical for everything outside the astral planes).
	if err != nil || in.OldPassword == "" || len([]rune(in.NewPassword)) < 8 {
		return apierr.JSON(http.StatusBadRequest, invalidChange)
	}

	user := models.CurrentUser(r)
	if !hash.Check(in.OldPassword, user.Password) {
		return apierr.JSON(http.StatusBadRequest, "incorrect current password")
	}
	hashed, err := hash.Make(r, in.NewPassword)
	if errors.Is(err, hash.ErrTooLong) {
		// bcrypt reads at most 72 bytes; Bun had no upper bound.
		return apierr.JSON(http.StatusBadRequest, invalidChange)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, user, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}
	if err := apitokens.RevokeOthers(r, user.ID, apitokens.Current(r)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
