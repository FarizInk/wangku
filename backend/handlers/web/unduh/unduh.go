// Package unduh serves the APK download: the signed-in users' page and the
// APK itself, which is public so the landing page's link works for guests.
package unduh

import (
	"fmt"
	"net/http"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/settings"
	"app/uploads"
)

// Props are the Download page's props: whether an APK is uploaded, how big
// it is, and where to get it (a plain file link, not an Inertia visit).
type Props struct {
	APKAvailable bool   `json:"apkAvailable"`
	SizeLabel    string `json:"sizeLabel,omitempty"`
	URL          string `json:"url"`
}

// Component names the page file.
func (Props) Component() string { return "Download" }

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Download"})
	props := Props{URL: "/unduh/apk"}

	name, err := settings.Get(r, uploads.APKSetting)
	if err != nil {
		return web.Fail(err)
	}
	if name != "" {
		disk, path := uploads.Disk(), uploads.APKDir+"/"+name
		exists, err := disk.Exists(r, path)
		if err != nil {
			return web.Fail(err)
		}
		if exists {
			size, err := disk.Size(r, path)
			if err != nil {
				return web.Fail(err)
			}
			props.APKAvailable, props.SizeLabel = true, megabytes(size)
		}
	}

	return inertia.RenderPage(props)
}

// megabytes is a size as "5.5 MB", at least 0.1.
func megabytes(n int64) string {
	return fmt.Sprintf("%.1f MB", max(float64(n)/(1<<20), 0.1))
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
