package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("username").Unique()
		table.String("password")
		table.RememberToken()
		table.Enum("role", "admin", "user")
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}
