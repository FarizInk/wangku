// Package settings reads and writes the key/value settings the admin manages
// (AI endpoint, APK file name).
package settings

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Get returns a setting's value, "" when it is not set.
func Get(ctx context.Context, key string) (string, error) {
	row, err := model.Find[models.Setting](ctx, key)
	if db.IsNotFound(err) {
		return "", nil
	}

	return row.Value, err
}

// Set stores a setting, replacing its value.
func Set(ctx context.Context, key, value string) error {
	_, _, err := model.UpdateOrCreate[models.Setting](ctx, db.Values{"key": key}, db.Values{"value": value})

	return err
}
