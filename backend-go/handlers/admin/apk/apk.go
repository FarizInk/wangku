// Package apk serves the admin's APK upload.
package apk

import (
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/settings"
	"app/uploads"
)

// Page is the data of the admin.apk view.
type Page struct {
	Shell     admin.Shell
	Installed bool
}

func Edit(r *web.Request) *web.Response {
	name, err := settings.Get(r, uploads.APKSetting)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("admin.apk", Page{
		Shell:     admin.NewShell(r, "apk", "APK", "Upload the Android app for users to download."),
		Installed: name != "",
	})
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

	return web.Redirect("/admin/apk?ok=apk-terpasang")
}
