// Package scan serves POST /api/scan: a multipart receipt photo in, a
// transaction draft out, with Bun's bodies.
package scan

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/apierr"
	"app/models"
	"app/scan"
	"app/services"
	"app/uploads"
)

// MaxPhotoBytes is the largest photo accepted (10 MB).
const MaxPhotoBytes = 10 << 20

// Store reads the "photo" upload and scans it. The photo's type comes from
// its bytes (PNG, WebP, else JPEG), not from the client's header.
func Store(r *web.Request) *web.Response {
	var form struct {
		Photo *web.Upload `json:"photo"`
	}
	if err := r.BindInto(&form); err != nil || form.Photo == nil {
		return apierr.JSON(http.StatusBadRequest, "photo: photo field is required")
	}
	if form.Photo.Size > MaxPhotoBytes {
		return apierr.JSON(http.StatusBadRequest, "photo: max 10MB")
	}
	file, err := form.Photo.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	photo, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}

	result, err := scan.Run(r, services.From(r).AI, models.CurrentUser(r).ID, photo, uploads.PhotoMime(form.Photo.ContentType()))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}
