package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRouletteChoicesTable(ctx context.Context) error {
	return schema.Create(ctx, "roulette_choices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Unique().Constrained().CascadeOnDelete()
		table.String("show").Length(16).Default("")
		table.String("length").Length(16).Default("")
		table.String("shape").Length(16).Default("")
		table.Timestamps()
	})
}
