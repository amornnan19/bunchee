package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLedgerEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "ledger_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// NO ACTION, not RESTRICT, so db.FailureOf reports a foreign key violation.
		table.ForeignID("category_id").References("categories").NoActionOnDelete()
		table.String("kind").Length(8)
		table.Date("entry_date")
		table.String("description").Length(500)
		table.String("counterparty").Length(255).Nullable()
		table.String("counterparty_tax_id").Length(13).Nullable()
		// amount is before VAT; total is amount plus vat_amount, computed on the server.
		table.Decimal("amount", 14, 2)
		table.Decimal("vat_amount", 14, 2).Default(0)
		table.Decimal("withholding_amount", 14, 2).Default(0)
		table.Decimal("total", 14, 2)
		table.String("attachment_path").Nullable()
		table.String("attachment_name").Nullable()
		table.Timestamps()
		table.Index("user_id", "entry_date")
		table.Check("ledger_entries_amount_check", "amount > 0")
		table.Check("ledger_entries_vat_amount_check", "vat_amount >= 0")
		table.Check("ledger_entries_withholding_amount_check", "withholding_amount >= 0")
	})
}
