package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTrashedAtToMediaItemsTable(ctx context.Context) error {
	return schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.Timestamp("trashed_at").Nullable().Index()
	})
}
