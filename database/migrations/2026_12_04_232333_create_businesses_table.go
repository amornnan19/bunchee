package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBusinessesTable(ctx context.Context) error {
	return schema.Create(ctx, "businesses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("address")
		table.String("tax_id").Length(13).Nullable()
		table.String("branch_code").Length(5).Default("00000")
		table.String("phone").Nullable()
		table.String("email").Nullable()
		table.Boolean("vat_registered").Default(false)
		table.Decimal("vat_rate", 5, 2).Default("7.00")
		table.Timestamps()
	})
}
