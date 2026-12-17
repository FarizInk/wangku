// Package uploads names the disk that keeps receipt photos (DATA_DIR/uploads)
// and maps photo types to file extensions the way Bun's uploads.ts did.
package uploads

import (
	"path"

	"go.laravel.com/storage"
)

// DiskName is the storage disk bootstrap configures at DATA_DIR/uploads.
const DiskName = "uploads"

// Disk returns the uploads disk.
func Disk() *storage.Disk { return storage.Use(DiskName) }

// Photo types Wangku stores; anything else is kept as JPEG, as in Bun.
var extByMime = map[string]string{"image/png": "png", "image/webp": "webp", "image/jpeg": "jpg"}

var mimeByExt = map[string]string{"png": "image/png", "webp": "image/webp", "jpg": "image/jpeg"}

// PhotoMime narrows a detected content type to the three photo types.
func PhotoMime(contentType string) string {
	if _, ok := extByMime[contentType]; ok {
		return contentType
	}

	return "image/jpeg"
}

// ExtOf returns the file extension for a photo MIME type.
func ExtOf(mime string) string { return extByMime[PhotoMime(mime)] }

// MimeOf returns the Content-Type to serve a stored filename with.
func MimeOf(filename string) string {
	ext := path.Ext(filename)
	if ext != "" {
		if mime, ok := mimeByExt[ext[1:]]; ok {
			return mime
		}
	}

	return "application/octet-stream"
}

// The APK lives at apk/wangku.apk on the uploads disk, as in Bun; the
// apk_filename setting records that one has been uploaded.
const (
	APKDir     = "apk"
	APKName    = "wangku.apk"
	APKSetting = "apk_filename"
)
