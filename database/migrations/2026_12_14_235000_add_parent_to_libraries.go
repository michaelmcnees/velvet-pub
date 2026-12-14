package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A library's extra folders are child libraries, so every path stays relative to one folder.
func addParentToLibraries(ctx context.Context) error {
	return schema.Alter(ctx, "libraries", func(table *schema.Blueprint) {
		table.ForeignID("parent_id").Nullable().References("libraries").CascadeOnDelete()
	})
}
