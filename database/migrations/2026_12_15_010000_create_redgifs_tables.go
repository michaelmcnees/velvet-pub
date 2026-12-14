package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRedgifsTables(ctx context.Context) error {
	err := schema.Create(ctx, "redgifs_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("library_id").Nullable().References("libraries").NullOnDelete()
		table.String("folder").Default("RedGIFs")
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "redgifs_follows", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("name")
		table.Boolean("auto_save").Default(false)
		table.Timestamp("checked_at").Nullable()
		table.Timestamps()
		table.Unique("user_id", "kind", "name")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "redgifs_posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("redgifs_id").Unique()
		table.String("user_name")
		table.Text("description").Nullable()
		table.JSON("tags").Default("[]")
		table.Integer("width")
		table.Integer("height")
		table.BigInteger("duration_ms").Nullable()
		table.Boolean("has_audio").Default(false)
		table.Timestamp("posted_at").Index()
		table.String("thumbnail_path").Nullable()
		table.ForeignID("media_item_id").Nullable().References("media_items").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "redgifs_follow_post", func(table *schema.Blueprint) {
		table.ForeignID("follow_id").References("redgifs_follows").CascadeOnDelete()
		table.ForeignID("post_id").References("redgifs_posts").CascadeOnDelete()
		table.Unique("follow_id", "post_id")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.Text("source_url").Nullable()
	})
}
