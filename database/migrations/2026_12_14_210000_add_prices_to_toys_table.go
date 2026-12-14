package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPricesToToysTable(ctx context.Context) error {
	return schema.Alter(ctx, "toys", func(table *schema.Blueprint) {
		table.Integer("price_cents").Nullable()
		table.Integer("previous_price_cents").Nullable()
		table.String("currency").Length(3).Nullable()
		table.Timestamp("price_checked_at").Nullable()
		table.Timestamp("price_dropped_at").Nullable()
	})
}
