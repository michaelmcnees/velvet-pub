package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	})
}
