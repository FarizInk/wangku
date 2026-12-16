package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("transaction_id").References("transactions").CascadeOnDelete()
		table.String("nama")
		table.Double("qty").Default(1)
		table.BigInteger("unit_price").Default(0)
		table.BigInteger("line_total").Nullable()
		table.Integer("sort").Default(0)
	})
}
