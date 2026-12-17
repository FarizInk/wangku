package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createSessionsTable is session.CreateTable with a UUID user_id, since
// users are keyed by UUID (see docs/session.md).
func createSessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "sessions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.UUID("user_id").Nullable().Index()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.LongText("payload")
		table.Timestamp("last_activity").Index()
	})
}
