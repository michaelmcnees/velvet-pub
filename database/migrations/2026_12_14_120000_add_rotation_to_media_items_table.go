package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A null rotation marks files processed before rotation was read, so their dimensions get rechecked.
func addRotationToMediaItemsTable(ctx context.Context) error {
	return schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.SmallInteger("rotation").Nullable()
	})
}
