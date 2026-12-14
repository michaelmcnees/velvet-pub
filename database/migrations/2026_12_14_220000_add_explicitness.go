package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addExplicitness(ctx context.Context) error {
	err := schema.Alter(ctx, "media_items", func(table *schema.Blueprint) {
		table.String("explicitness").Length(12).Nullable().Index()
		table.Boolean("explicitness_manual").Default(false)
		table.Timestamp("classified_at").Nullable()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "roulette_choices", func(table *schema.Blueprint) {
		table.String("heat").Length(12).Default("")
	})
}
