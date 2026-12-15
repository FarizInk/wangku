// Package auth serves the Android client's login and change-password
// endpoints, with the same bodies and status codes as the Bun backend.
package auth

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/apierr"
	"app/clock"
	"app/models"
	"app/passwords"
	"app/sessions"
)

type loginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login exchanges username + password for a bearer token.
func Login(r *web.Request) *web.Response {
	in, err := r.Bind[loginInput]()
	if err != nil || in.Username == "" || in.Password == "" {
		return apierr.JSON(http.StatusUnauthorized, "invalid")
	}

	user, err := db.SelectOne[models.User](r, "SELECT * FROM users WHERE username = ?", in.Username)
	missing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !missing {
		return web.Fail(err)
	}
	if missing || user.Active != 1 {
		return apierr.JSON(http.StatusUnauthorized, "invalid")
	}
	if ok, err := passwords.Verify(in.Password, user.PasswordHash); err != nil || !ok {
		return apierr.JSON(http.StatusUnauthorized, "invalid")
	}

	token, err := sessions.Create(r, user.ID)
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

// ChangePassword replaces the signed-in user's password after checking the
// current one. Runs behind the bearer guard.
func ChangePassword(r *web.Request) *web.Response {
	in, err := r.Bind[changePasswordInput]()
	// zod counts UTF-16 code units; Go's len counts bytes, so count runes
	// (identical for everything outside the astral planes).
	if err != nil || in.OldPassword == "" || len([]rune(in.NewPassword)) < 8 {
		return apierr.JSON(http.StatusBadRequest, "oldPassword/newPassword invalid (new must be ≥ 8 chars)")
	}

	user := models.CurrentUser(r)
	if ok, err := passwords.Verify(in.OldPassword, user.PasswordHash); err != nil || !ok {
		return apierr.JSON(http.StatusBadRequest, "incorrect current password")
	}
	hash, err := passwords.Hash(in.NewPassword)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Exec(r, "UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?", hash, clock.ISO(r), user.ID); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
