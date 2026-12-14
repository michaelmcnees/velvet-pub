package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDiaryPinToUsers(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("diary_pin").Nullable()
	})
}
