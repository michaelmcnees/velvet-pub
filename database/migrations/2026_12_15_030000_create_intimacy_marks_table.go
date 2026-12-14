package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIntimacyMarksTable(ctx context.Context) error {
	return schema.Create(ctx, "intimacy_marks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("slug").Length(80)
		table.Boolean("want").Default(false)
		table.Boolean("loved").Default(false)
		table.Timestamps()
		table.Unique("user_id", "slug")
	})
}
