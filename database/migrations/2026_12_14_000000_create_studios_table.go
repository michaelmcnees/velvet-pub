package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStudiosTable(ctx context.Context) error {
	return schema.Create(ctx, "studios", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name").Unique()
		table.Text("url").Nullable()
		table.Text("details").Nullable()
		table.ForeignID("parent_id").Nullable().References("studios").NullOnDelete()
		table.Timestamps()
	})
}
