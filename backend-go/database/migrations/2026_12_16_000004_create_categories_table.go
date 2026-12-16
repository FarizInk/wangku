package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A NULL user_id marks a global category, managed by the admin.
func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Nullable().Constrained()
		table.Enum("arah", "in", "out")
		table.String("nama")
		table.String("icon").Nullable()
		table.Timestamps()

		table.Unique("user_id", "arah", "nama")
	})
}
