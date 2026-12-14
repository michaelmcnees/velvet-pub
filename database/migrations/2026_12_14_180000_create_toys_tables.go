package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createToysTables(ctx context.Context) error {
	err := schema.Create(ctx, "toys", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("kind").Length(20)
		table.String("brand").Nullable()
		table.String("material").Length(20).Nullable()
		table.Text("care_notes").Default("")
		table.Text("url").Nullable()
		table.Boolean("wishlist").Default(false).Index()
		table.Boolean("private").Default(true)
		table.Date("last_used_on").Nullable()
		table.String("photo_path").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "diary_entry_toy", func(table *schema.Blueprint) {
		table.ForeignID("diary_entry_id").Constrained().CascadeOnDelete()
		table.ForeignID("toy_id").Constrained().CascadeOnDelete()
		table.Unique("diary_entry_id", "toy_id")
	})
}
