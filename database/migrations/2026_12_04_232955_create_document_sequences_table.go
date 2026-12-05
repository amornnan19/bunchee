package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocumentSequencesTable(ctx context.Context) error {
	return schema.Create(ctx, "document_sequences", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("type").Length(16)
		table.String("period").Length(6)
		table.Integer("last_number").Default(0)
		table.Timestamps()
		table.Unique("user_id", "type", "period")
	})
}
