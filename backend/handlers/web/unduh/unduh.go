// Package unduh serves the APK download: the signed-in users' page and the
// public link, which the landing page offers to guests.
package unduh

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/version"
)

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

// Download leads to the APK released with this server's version (the newest
// one on a dev build), so a server that lags behind never hands out an app
// too new for it. The address stays ours, so links handed out before the
// releases moved to GitHub keep working.
func Download(*web.Request) *web.Response { return web.Redirect(version.APKURL()) }
