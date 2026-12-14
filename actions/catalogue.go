package actions

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

type CatalogueKind string

const (
	CatalogueCreators CatalogueKind = "creators"
	CatalogueStudios  CatalogueKind = "studios"
	CatalogueTags     CatalogueKind = "tags"
)

// CatalogueEntry is one card on a browse page: a creator, studio or tag with how many visible items
// it has and the newest of them to use as its cover.
type CatalogueEntry struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Items   int    `json:"items"`
	CoverID int64  `json:"cover_id"`
}

type CatalogueFilters struct {
	Q    string `json:"q"`
	Sort string `json:"sort"`
}

// CataloguePage lists the creators, studios or tags that have at least one visible item.
func CataloguePage(ctx context.Context, kind CatalogueKind, filters CatalogueFilters, page pagination.Page) (*pagination.SimplePaginator[CatalogueEntry], error) {
	var query *db.Query
	switch kind {
	case CatalogueCreators:
		query = db.Table("creators as e").
			Join("creator_media_item as p", "p.creator_id", "=", "e.id").
			Join("media_items as m", "m.id", "=", "p.media_item_id")
	case CatalogueTags:
		query = db.Table("tags as e").
			Join("media_item_tag as p", "p.tag_id", "=", "e.id").
			Join("media_items as m", "m.id", "=", "p.media_item_id")
	default:
		query = db.Table("studios as e").Join("media_items as m", "m.studio_id", "=", "e.id")
	}

	query = query.
		SelectRaw("e.id, e.name, count(*) as items, max(m.id) as cover_id").
		WhereNotNull("m.processed_at").
		WhereNull("m.missing_at").
		WhereNull("m.trashed_at").
		GroupBy("e.id", "e.name")

	if term := strings.TrimSpace(filters.Q); term != "" {
		pattern := "%" + escapeLike(term) + "%"
		if kind == CatalogueCreators {
			query = query.WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereLike("e.name", pattern, false).
					OrWhereRaw("exists (select 1 from creator_aliases a where a.creator_id = e.id and a.alias ilike ?)", pattern)
			})
		} else {
			query = query.WhereLike("e.name", pattern, false)
		}
	}

	if filters.Sort == "name" {
		query = query.OrderBy("e.name").OrderBy("e.id")
	} else {
		query = query.OrderByRaw("count(*) desc").OrderBy("e.name").OrderBy("e.id")
	}

	return query.SimplePaginate[CatalogueEntry](ctx, page)
}
