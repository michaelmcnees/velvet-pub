package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBookmarksTables(ctx context.Context) error {
	err := schema.Create(ctx, "bookmarks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("url")
		table.String("site")
		table.Text("title")
		table.Text("notes").Nullable()
		table.Text("embed_url").Nullable()
		table.String("thumbnail_path").Nullable()
		table.Boolean("private").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "bookmark_tag", func(table *schema.Blueprint) {
		table.ForeignID("bookmark_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()
		table.Unique("bookmark_id", "tag_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "bookmark_creator", func(table *schema.Blueprint) {
		table.ForeignID("bookmark_id").Constrained().CascadeOnDelete()
		table.ForeignID("creator_id").Constrained().CascadeOnDelete()
		table.Unique("bookmark_id", "creator_id")
	})
}
