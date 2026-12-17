// Package apk serves the admin's APK upload.
package apk

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/settings"
	"app/uploads"
)

// Props are the Admin/Apk page's props.
type Props struct {
	Installed bool `json:"installed"`
}

// Component names the page file.
func (Props) Component() string { return "Admin/Apk" }

func Edit(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "APK"})
	name, err := settings.Get(r, uploads.APKSetting)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.RenderPage(Props{Installed: name != ""})
}

// Store replaces the APK everyone downloads. The stored name is fixed; the
// client's file name is never used.
func Store(r *web.Request) *web.Response {
	var form struct {
		APK *web.Upload `json:"apk"`
	}
	if err := r.BindInto(&form); err != nil || form.APK == nil {
		return web.Redirect("/admin/apk")
	}
	if _, err := form.APK.StoreAs(r, uploads.Disk(), uploads.APKDir, uploads.APKName); err != nil {
		return web.Fail(err)
	}
	if err := settings.Set(r, uploads.APKSetting, uploads.APKName); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "APK ready to download.")

	return web.Redirect("/admin/apk")
}
