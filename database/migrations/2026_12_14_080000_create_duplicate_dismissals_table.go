package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDuplicateDismissalsTable(ctx context.Context) error {
	return schema.Create(ctx, "duplicate_dismissals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("first_id").References("media_items").CascadeOnDelete()
		table.ForeignID("second_id").References("media_items").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("first_id", "second_id")
	})
}
