package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"

	"app/models"
)

// CollectionCard is a collection as the collections page shows it.
type CollectionCard struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	OwnerID   int64   `json:"owner_id"`
	OwnerName string  `json:"owner_name"`
	Smart     bool    `json:"smart"`
	Shared    int     `json:"shared"`
	Items     int     `json:"items"`
	CoverID   *int64  `json:"cover_id"`
	Filters   *string `json:"-"`
}

// VisibleCollections lists the collections a person owns or has been shared, with counts and covers.
func VisibleCollections(ctx context.Context, viewer int64) ([]CollectionCard, error) {
	cards, err := db.Table("collections as c").
		Join("users as u", "u.id", "=", "c.user_id").
		SelectRaw(`c.id, c.name, c.user_id as owner_id, u.name as owner_name, c.smart_filters is not null as smart,
			c.smart_filters::text as filters,
			(select count(*) from collection_shares s where s.collection_id = c.id) as shared,
			(select count(*) from collection_items ci join media_items m on m.id = ci.media_item_id
				where ci.collection_id = c.id and m.processed_at is not null and m.missing_at is null and m.trashed_at is null) as items,
			coalesce(c.cover_id, (select max(ci.media_item_id) from collection_items ci join media_items m on m.id = ci.media_item_id
				where ci.collection_id = c.id and m.trashed_at is null)) as cover_id`).
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereEq("c.user_id", viewer).
				OrWhereRaw("exists (select 1 from collection_shares s where s.collection_id = c.id and s.user_id = ?)", viewer)
		}).
		OrderBy("c.name").
		OrderBy("c.id").
		Get[CollectionCard](ctx)
	if err != nil {
		return nil, err
	}

	// A smart collection's count and cover come from running its filters.
	for i := range cards {
		if !cards[i].Smart || cards[i].Filters == nil {
			continue
		}
		filters := SmartFilters(cards[i].Filters, viewer)
		if cards[i].Items, err = filters.Query().Count(ctx); err != nil {
			return nil, err
		}
		if cards[i].CoverID == nil {
			latest, err := filters.Query().Latest("id").Limit(1).Get(ctx)
			if err != nil {
				return nil, err
			}
			if len(latest) > 0 {
				cards[i].CoverID = &latest[0].ID
			}
		}
	}

	return cards, nil
}

// SmartFilters decodes a smart collection's saved filters for one viewer.
func SmartFilters(saved *string, viewer int64) MediaFilters {
	var filters MediaFilters
	if saved != nil {
		_ = json.Unmarshal([]byte(*saved), &filters)
	}
	filters.Viewer = viewer
	// A saved filter never reaches into someone's private lists or favorites.
	filters.List, filters.Liked, filters.Collection, filters.Seed = 0, false, 0, ""

	return filters
}

// EncodeSmartFilters keeps only what defines which items belong, not how they're sorted.
func EncodeSmartFilters(filters MediaFilters) (string, error) {
	filters.Sort, filters.Seed, filters.List, filters.Liked, filters.Collection = "", "", 0, false, 0
	encoded, err := json.Marshal(filters)

	return string(encoded), err
}

func AddToCollection(ctx context.Context, collection *models.Collection, itemIDs []int64) error {
	rows := make([]db.Values, len(itemIDs))
	for i, id := range itemIDs {
		rows[i] = db.Values{"collection_id": collection.ID, "media_item_id": id}
	}
	if _, err := db.Table("collection_items").InsertOrIgnore(ctx, rows...); err != nil {
		return err
	}
	_, err := db.Table("collections").WhereEq("id", collection.ID).Update(ctx, db.Values{"updated_at": db.Raw("now()")})

	return err
}
