package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The id is the client's UUID. created_at/updated_at are the client's
// ISO-8601 strings, stored verbatim and compared as strings for last-write-
// wins sync, so they are string columns rather than Timestamps().
func createTransactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "transactions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.ForeignUUID("user_id").Constrained()
		table.Enum("arah", "in", "out")
		table.String("tanggal").Length(10)
		table.BigInteger("amount")
		table.String("title").Nullable()
		table.String("pihak").Nullable()
		table.String("dompet").Nullable()
		table.Text("catatan").Nullable()
		table.ForeignUUID("kategori_id").Nullable().References("categories")
		table.ForeignUUID("photo").Nullable().References("photos")
		table.Enum("source", "manual", "scan")
		table.Boolean("deleted").Default(false)
		table.String("created_at")
		table.String("updated_at")

		table.Index("user_id", "tanggal")
		table.Index("user_id", "updated_at")
	})
}
