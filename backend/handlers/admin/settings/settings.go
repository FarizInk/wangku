// Package settings serves the admin's AI settings for receipt scans.
package settings

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/settings"
)

// Props are the Admin/Settings page's props. The API key itself is never
// sent, only whether one is saved.
type Props struct {
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
	HasKey  bool   `json:"hasKey"`
}

// Component names the page file.
func (Props) Component() string { return "Admin/Settings" }

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Settings"})
	var props Props
	var err error
	if props.BaseURL, err = settings.Get(r, "ai_base_url"); err != nil {
		return web.Fail(err)
	}
	if props.Model, err = settings.Get(r, "ai_model"); err != nil {
		return web.Fail(err)
	}
	key, err := settings.Get(r, "ai_api_key")
	if err != nil {
		return web.Fail(err)
	}
	props.HasKey = key != ""

	return inertia.RenderPage(props)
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
	inertia.Flash(r, "toast", "AI settings saved.")

	return web.Redirect("/admin/settings")
}
