package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCustomersTable(ctx context.Context) error {
	return schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("address").Nullable()
		table.String("tax_id").Length(13).Nullable()
		table.String("branch_code").Length(5).Nullable()
		table.String("contact_name").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Timestamps()
		table.Index("user_id", "name")
	})
}
