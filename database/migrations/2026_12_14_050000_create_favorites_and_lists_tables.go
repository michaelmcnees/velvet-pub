package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFavoritesAndListsTables(ctx context.Context) error {
	err := schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("user_id", "media_item_id")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "lists", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(120)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "list_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("list_id").Constrained().CascadeOnDelete()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("list_id", "media_item_id")
	})
}
