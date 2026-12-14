package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStashDBKeyToWhisparrSettings(ctx context.Context) error {
	return schema.Alter(ctx, "whisparr_settings", func(table *schema.Blueprint) {
		table.Text("stash_db_key").Nullable()
	})
}
