package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCollectionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "collections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.Text("description").Nullable()
		table.ForeignID("cover_id").Nullable().References("media_items").NullOnDelete()
		table.JSONB("smart_filters").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "collection_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("collection_id").Constrained().CascadeOnDelete()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("collection_id", "media_item_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "collection_shares", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("collection_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permission").Length(20)
		table.Timestamps()

		table.Unique("collection_id", "user_id")
	})
}
