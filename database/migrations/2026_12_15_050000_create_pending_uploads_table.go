package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPendingUploadsTable(ctx context.Context) error {
	return schema.Create(ctx, "pending_uploads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("library_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.BigInteger("size")
		table.Timestamps()
		table.Index("updated_at")
	})
}
