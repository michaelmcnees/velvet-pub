package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProgressColumns(ctx context.Context) error {
	err := schema.Alter(ctx, "libraries", func(table *schema.Blueprint) {
		table.Timestamp("scan_started_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.Timestamp("failed_at").Nullable()
	})
}
