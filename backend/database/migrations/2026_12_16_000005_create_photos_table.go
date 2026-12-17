package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A photo stays temp until a transaction claims it.
func createPhotosTable(ctx context.Context) error {
	return schema.Create(ctx, "photos", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained()
		table.String("filename")
		table.Boolean("temp").Default(true)
		table.Timestamps()
	})
}
