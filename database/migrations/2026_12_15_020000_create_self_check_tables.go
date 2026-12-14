package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSelfCheckTables(ctx context.Context) error {
	if err := schema.Create(ctx, "self_checks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.Date("checked_on")
		table.Text("note").Nullable()
		table.Timestamps()
		table.Index("user_id", "kind", "checked_on")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "self_check_reminders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind").Length(20)
		table.Timestamps()
		table.Unique("user_id", "kind")
	})
}
