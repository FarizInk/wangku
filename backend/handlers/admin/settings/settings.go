// Package settings serves the admin's AI settings for receipt scans.
package settings

import (
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/settings"
)

// Page is the data of the admin.settings view. The API key itself is never
// rendered, only whether one is saved.
type Page struct {
	Shell    admin.Shell
	BaseURL  string
	Model    string
	KeySaved bool
}

func Edit(r *web.Request) *web.Response {
	page := Page{Shell: admin.NewShell(r, "ai", "AI settings", "Receipt scans via your 9Router.")}
	var err error
	if page.BaseURL, err = settings.Get(r, "ai_base_url"); err != nil {
		return web.Fail(err)
	}
	if page.Model, err = settings.Get(r, "ai_model"); err != nil {
		return web.Fail(err)
	}
	key, err := settings.Get(r, "ai_api_key")
	if err != nil {
		return web.Fail(err)
	}
	page.KeySaved = key != ""

	return web.View("admin.settings", page)
}

// Update stores the three settings as typed; an empty API key keeps the
// saved one.
func Update(r *web.Request) *web.Response {
	if err := settings.Set(r, "ai_base_url", r.FormValue("base_url")); err != nil {
		return web.Fail(err)
	}
	if err := settings.Set(r, "ai_model", r.FormValue("model")); err != nil {
		return web.Fail(err)
	}
	if key := r.FormValue("api_key"); key != "" {
		if err := settings.Set(r, "ai_api_key", key); err != nil {
			return web.Fail(err)
		}
	}

	return web.Redirect("/admin/settings?ok=ai-tersimpan")
}
