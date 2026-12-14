package migrations

import (
	"context"

	"go.laravel.com/db"
)

// Sharing a bookmark is opt-in, so ones saved before that rule start out private too.
func makeBookmarksPrivateByDefault(ctx context.Context) error {
	if _, err := db.Exec(ctx, `alter table bookmarks alter column private set default true`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `update bookmarks set private = true`)

	return err
}
