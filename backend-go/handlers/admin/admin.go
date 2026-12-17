// Package admin holds what the admin panel's pages share (backend/src/routes/
// admin.tsx): the guard, the page shell and the error page.
package admin

import (
	"net/http"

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

// okMessages are the success banners a ?ok=<code> redirect asks for; user
// input is never echoed.
var okMessages = map[string]string{
	"user-dibuat":       "User created.",
	"password-direset":  "Password reset.",
	"pengguna-nonaktif": "User deactivated.",
	"pengguna-aktif":    "User activated.",
	"kategori-ditambah": "Category added.",
	"kategori-dinama":   "Category renamed.",
	"ai-tersimpan":      "AI settings saved.",
	"apk-terpasang":     "APK ready to download.",
}

// Shell is the head of every admin page: title, description, the active
// pill of the sub-nav and the success banner.
type Shell struct {
	Active string
	Title  string
	Desc   string
	OK     string
}

// NewShell builds the shell for the page active, with the banner the
// request's ?ok= code names.
func NewShell(r *web.Request, active, title, desc string) Shell {
	return Shell{Active: active, Title: title, Desc: desc, OK: okMessages[r.URL.Query().Get("ok")]}
}

// Failed is Bun's bare error page: 400 with the message.
func Failed(message string) *web.Response {
	return web.View("admin.error", map[string]string{"Message": message}).WithStatus(http.StatusBadRequest)
}
