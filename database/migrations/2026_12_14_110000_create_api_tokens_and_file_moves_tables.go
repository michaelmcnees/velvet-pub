package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAPITokensAndFileMovesTables(ctx context.Context) error {
	err := schema.Create(ctx, "api_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("token_hash").Length(64).Unique()
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "file_moves", func(table *schema.Blueprint) {
		table.ID()
		table.String("batch").Length(36).Index()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.Text("from_path")
		table.Text("to_path")
		table.Timestamp("moved_at").UseCurrent()
		table.Timestamp("undone_at").Nullable()
	})
}
