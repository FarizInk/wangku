package migrations

import (
	"context"
	_ "embed"

	"go.laravel.com/db"
)

// wangkuSchema is a verbatim copy of the Bun backend's schema.sql. Every
// statement is IF NOT EXISTS, so running it on a database Bun created leaves
// the tables and rows untouched.
//
//go:embed 0001_wangku_schema.sql
var wangkuSchema string

func wangkuSchemaUp(ctx context.Context) error {
	_, err := db.Unprepared(ctx, wangkuSchema)

	return err
}
