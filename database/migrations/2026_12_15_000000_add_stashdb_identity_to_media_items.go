package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStashDBIdentityToMediaItems(ctx context.Context) error {
	return schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.String("video_phash").Length(16).Nullable()
		table.String("stash_id").Length(64).Nullable().Index()
		table.Timestamp("identified_at").Nullable()
	})
}
