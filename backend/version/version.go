// Package version is the server's place in the repo-wide version (the root
// VERSION file) and the oldest Android app it still works with. Rules for
// bumping either: CLAUDE.md "Versioning".
package version

import (
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

// Current is the VERSION this binary was built from, set with
// -ldflags "-X app/version.Current=1.2.0" (docker/Dockerfile's WANGKU_VERSION).
// Builds without it, such as dev and tests, are "dev".
var Current = "dev"

// MinAndroid is the oldest app this server's API still works with. Raise it
// only in the change that breaks older apps, and only to a version that is
// released by then (.github/workflows/web-image.yml checks it is <= VERSION).
const MinAndroid = "1.1.0"

// Header carries the app's version on every Android request.
const Header = "X-Wangku-Version"

const releases = "https://github.com/FarizInk/wangku/releases"

// Semver is MAJOR.MINOR.PATCH; anything after a "-" or "+" is ignored.
type Semver struct{ Major, Minor, Patch int }

// Parse reads "1.2.3", "1.2.3-dev" or "1.2.3+build".
func Parse(s string) (Semver, bool) {
	core, _, _ := strings.Cut(s, "-")
	core, _, _ = strings.Cut(core, "+")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return Semver{}, false
	}
	var n [3]int
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < 0 || p == "" || (len(p) > 1 && p[0] == '0') {
			return Semver{}, false
		}
		n[i] = v
	}

	return Semver{n[0], n[1], n[2]}, true
}

// Less reports whether v comes before o.
func (v Semver) Less(o Semver) bool {
	if v.Major != o.Major {
		return v.Major < o.Major
	}
	if v.Minor != o.Minor {
		return v.Minor < o.Minor
	}

	return v.Patch < o.Patch
}

// APKURL is the APK released together with this server's version, so a phone
// is never sent to an app newer than its server. A dev build has no release
// of its own and points at the newest.
func APKURL() string {
	if _, ok := Parse(Current); !ok {
		return releases + "/latest/download/wangku.apk"
	}

	return releases + "/download/android-v" + Current + "/wangku.apk"
}

// Gate is /api middleware: an app older than MinAndroid (or one whose version
// doesn't parse) gets 426, so it shows its update screen instead of syncing
// against an API it doesn't speak. A request without the header passes: apps
// before 1.1.0 don't send one, nor do the contract goldens.
type Gate struct{}

func (Gate) Handle(r *web.Request, next web.Next) *web.Response {
	sent := r.Header.Get(Header)
	if sent == "" {
		return next(r)
	}
	app, ok := Parse(sent)
	if minimum, _ := Parse(MinAndroid); ok && !app.Less(minimum) {
		return next(r)
	}

	return web.JSON(map[string]string{"error": "update_required", "min_android": MinAndroid}).
		WithStatus(http.StatusUpgradeRequired)
}
