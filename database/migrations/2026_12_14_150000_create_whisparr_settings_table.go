package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWhisparrSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "whisparr_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("url")
		table.Text("api_key")
		table.ForeignID("library_id").Nullable().Constrained().NullOnDelete()
		table.Text("root_folder").Default("")
		table.Text("library_folder").Default("")
		table.Integer("quality_profile_id").Nullable()
		table.String("webhook_secret").Length(64).Unique()
		table.Timestamps()
	})
}
