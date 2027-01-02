// Package version answers the Android app's check on every open: which
// version this server is, the oldest app it works with, and the APK to get.
package version

import (
	"go.laravel.com/web"

	"app/version"
)

// Show needs no token: a signed-out app (and one too old to sign in) asks too.
func Show(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"version":     version.Current,
		"min_android": version.MinAndroid,
		"apk_url":     version.APKURL(),
	})
}
