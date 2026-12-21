// Package admin holds what the admin panel's pages share: the guard and the password rule.
package admin

import (
	"unicode/utf8"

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

// ShortPassword is the message for a password under the 8 characters that
// /api/auth/change-password also asks for.
const ShortPassword = "Use at least 8 characters."

// TooShort reports whether an admin-chosen password is under 8 characters.
func TooShort(password string) bool { return utf8.RuneCountInString(password) < 8 }
