package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDetailsToMediaItemsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.Text("title").Nullable()
		table.Text("details").Nullable()
		table.Date("date").Nullable()
		table.SmallInteger("rating").Nullable()
		table.ForeignID("studio_id").Nullable().References("studios").NullOnDelete()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "media_item_tag", func(table *schema.Blueprint) {
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("media_item_id", "tag_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "creator_media_item", func(table *schema.Blueprint) {
		table.ForeignID("creator_id").Constrained().CascadeOnDelete()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()

		table.Unique("creator_id", "media_item_id")
	})
}
