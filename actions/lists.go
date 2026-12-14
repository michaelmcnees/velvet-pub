package actions

import (
	"context"

	"go.laravel.com/db"
)

// AddToList puts items on a list, skipping any already there.
func AddToList(ctx context.Context, listID int64, itemIDs []int64) error {
	rows := make([]db.Values, len(itemIDs))
	for i, id := range itemIDs {
		rows[i] = db.Values{"list_id": listID, "media_item_id": id}
	}

	if _, err := db.Table("list_items").InsertOrIgnore(ctx, rows...); err != nil {
		return err
	}
	_, err := db.Table("lists").WhereEq("id", listID).Update(ctx, db.Values{"updated_at": db.Raw("now()")})

	return err
}
