package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMediaItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "media_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("library_id").Constrained().CascadeOnDelete()
		table.Text("path")
		table.String("kind")
		table.BigInteger("size")
		table.Timestamp("modified_at")
		table.String("oshash").Length(16).Nullable().Index()
		table.BigInteger("phash").Nullable()
		table.Integer("width").Nullable()
		table.Integer("height").Nullable()
		table.BigInteger("duration_ms").Nullable()
		table.Text("thumbnail_path").Nullable()
		table.Timestamp("processed_at").Nullable()
		table.Timestamp("missing_at").Nullable()
		table.Timestamps()

		table.Unique("library_id", "path")
		table.Index("processed_at", "id")
	})
}
