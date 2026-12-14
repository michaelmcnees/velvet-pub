package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDiaryTables(ctx context.Context) error {
	err := schema.Create(ctx, "diary_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("happened_on").Index()
		table.String("title").Nullable()
		table.Text("body").Default("")
		table.String("mood").Length(20).Nullable()
		table.Boolean("private").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "diary_entry_media", func(table *schema.Blueprint) {
		table.ForeignID("diary_entry_id").Constrained().CascadeOnDelete()
		table.ForeignID("media_item_id").Constrained().CascadeOnDelete()
		table.Unique("diary_entry_id", "media_item_id")
	})
}
