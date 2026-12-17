// Package photos serves GET /photo/{id} to the photo's owner, signed in by
// bearer token (Android) or web session.
package photos

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/apierr"
	"app/models"
	"app/uploads"
)

// Show streams the photo inline. Another user's photo, an unknown ID or a
// missing file is 404 {"error":"not found"}, as in Bun.
func Show(r *web.Request) *web.Response {
	photo, err := model.Query[models.Photo]().WhereEq("id", r.PathValue("id")).
		WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if db.IsNotFound(err) {
		return apierr.JSON(http.StatusNotFound, "not found")
	}
	if err != nil {
		return web.Fail(err)
	}
	disk := uploads.Disk()
	exists, err := disk.Exists(r, photo.Filename)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return apierr.JSON(http.StatusNotFound, "not found")
	}

	return web.DiskFile(disk, photo.Filename).
		WithHeader("Content-Type", uploads.MimeOf(photo.Filename)).
		WithHeader("Content-Disposition", "inline")
}
