package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addFolderRuleToLibrariesTable(ctx context.Context) error {
	return schema.Alter(ctx, "libraries", func(table *schema.Blueprint) {
		table.String("folder_rule").Length(20).Default("none")
		table.ForeignID("organizer_id").Nullable().References("users").NullOnDelete()
	})
}
