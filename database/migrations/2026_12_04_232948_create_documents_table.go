package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentsTable(ctx context.Context) error {
	return schema.Create(ctx, "documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// NO ACTION, not RESTRICT: PostgreSQL reports RESTRICT as SQLSTATE 23001, which db.FailureOf does not
		// classify as a foreign key violation.
		table.ForeignID("customer_id").Constrained().NoActionOnDelete()
		table.ForeignID("source_document_id").Nullable().References("documents").NullOnDelete()
		table.String("type").Length(16)
		table.String("status").Length(16).Default("open")
		table.String("number").Length(32)
		table.Date("issue_date")
		table.Date("due_date").Nullable()
		table.String("language").Length(2).Default("th")
		table.Boolean("vat_registered")
		table.Decimal("vat_rate", 5, 2)
		table.Decimal("subtotal", 14, 2)
		table.Decimal("vat_amount", 14, 2)
		table.Decimal("total", 14, 2)
		table.JSONB("seller")
		table.JSONB("buyer")
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Unique("user_id", "type", "number")
		table.Index("user_id", "type", "issue_date")
		table.Check("documents_subtotal_check", "subtotal >= 0")
		table.Check("documents_total_check", "total >= 0")
	})
}
