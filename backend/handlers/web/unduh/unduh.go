// Package unduh serves the APK download: the signed-in users' page and the
// public link, which the landing page offers to guests.
package unduh

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// latestAPK is the newest release's file: .github/workflows/android-release.yml
// publishes one for every Android change on main.
const latestAPK = "https://github.com/FarizInk/wangku/releases/latest/download/wangku.apk"

// Props are the Download page's props: where to get the APK (a plain file
// link, not an Inertia visit).
type Props struct {
	URL string `json:"url"`
}

// Component names the page file.
func (Props) Component() string { return "Download" }

func Show(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "Download"})

	return inertia.RenderPage(Props{URL: "/unduh/apk"})
}

// Download leads to the newest APK. The address stays ours, so links handed
// out before the releases moved to GitHub keep working.
func Download(*web.Request) *web.Response { return web.Redirect(latestAPK) }
