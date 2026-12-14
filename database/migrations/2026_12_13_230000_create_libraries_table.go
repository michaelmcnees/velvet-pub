package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLibrariesTable(ctx context.Context) error {
	return schema.Create(ctx, "libraries", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Text("path").Unique()
		table.String("kind").Default("general")
		table.Timestamp("scanned_at").Nullable()
		table.Timestamps()
	})
}
