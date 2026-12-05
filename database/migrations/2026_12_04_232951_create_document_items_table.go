package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "document_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("document_id").Constrained().CascadeOnDelete()
		table.Integer("position")
		table.Text("description")
		table.Decimal("quantity", 12, 2)
		table.String("unit").Length(32).Nullable()
		table.Decimal("unit_price", 14, 2)
		table.Decimal("amount", 14, 2)
		table.Unique("document_id", "position")
	})
}
