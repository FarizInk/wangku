// Package unduh serves the APK download: the signed-in users' page and the
// APK itself, which is public so the landing page's link works for guests.
package unduh

import (
	"net/http"

	"go.laravel.com/web"

	"app/settings"
	"app/uploads"
)

func Show(r *web.Request) *web.Response {
	return web.View("unduh", nil)
}

// Download streams the uploaded APK; 404 with Bun's text before an upload
// or when the file has gone.
func Download(r *web.Request) *web.Response {
	name, err := settings.Get(r, uploads.APKSetting)
	if err != nil {
		return web.Fail(err)
	}
	if name == "" {
		return web.Text("APK not uploaded yet").WithStatus(http.StatusNotFound)
	}
	disk, path := uploads.Disk(), uploads.APKDir+"/"+name
	exists, err := disk.Exists(r, path)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Text("APK not found").WithStatus(http.StatusNotFound)
	}

	return web.DiskDownload(disk, path, name).WithHeader("Content-Type", "application/vnd.android.package-archive")
}
