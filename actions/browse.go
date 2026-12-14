package actions

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

// MediaFilters is the query string shared by every grid: the library, browse pages and the viewer.
type MediaFilters struct {
	Show   string `json:"show"`
	Sort   string `json:"sort"`
	Seed   string `json:"seed"`
	Q      string `json:"q"`
	Rating int    `json:"rating"`
	Shape  string `json:"shape"`
	// Length narrows to videos: "short" clips or "long" form, split at models.LongForm.
	Length  string `json:"length"`
	Library int64  `json:"library"`
	// Folder narrows a library to one of its folders, at any depth below it.
	Folder     string `json:"folder"`
	Tag        int64  `json:"tag"`
	Creator    int64  `json:"creator"`
	Studio     int64  `json:"studio"`
	List       int64  `json:"list"`
	Collection int64  `json:"collection"`
	Liked      bool   `json:"liked"`
	Heat       string `json:"heat"`

	// Viewer is whose favorites and lists the filters read; handlers set it from the signed-in person.
	Viewer int64 `json:"-"`
}

// Query returns the visible items that match the filters, without any ordering.
func (f MediaFilters) Query() *model.Builder[models.MediaItem] {
	query := model.Query[models.MediaItem]().WhereNotNull("processed_at").WhereNull("missing_at").WhereNull("trashed_at")

	switch f.Show {
	case "photos":
		query = query.WhereEq("kind", models.MediaPhoto)
	case "videos":
		query = query.WhereEq("kind", models.MediaVideo)
	case "homemade":
		query = query.WhereHas("library", func(q *model.Builder[models.Library]) *model.Builder[models.Library] {
			return q.WhereEq("kind", models.LibraryHomemade)
		})
	}

	switch f.Length {
	case "short":
		query = query.WhereEq("kind", models.MediaVideo).WhereRaw("coalesce(duration_ms, 0) < ?", models.LongForm.Milliseconds())
	case "long":
		query = query.WhereEq("kind", models.MediaVideo).WhereRaw("duration_ms >= ?", models.LongForm.Milliseconds())
	}

	// A few percent either way still counts as square, so near-square crops don't flip-flop.
	switch f.Shape {
	case "vertical":
		query = query.WhereRaw("height > width * 1.05")
	case "horizontal":
		query = query.WhereRaw("width > height * 1.05")
	case "square":
		query = query.WhereRaw("width between height * 0.95 and height * 1.05")
	}

	switch f.Heat {
	case "covered":
		query = query.WhereIn("explicitness", []string{models.Clothed, models.Suggestive})
	case "bare":
		query = query.WhereIn("explicitness", []string{models.Nude, models.Explicit})
	case models.Clothed, models.Suggestive, models.Nude, models.Explicit:
		query = query.WhereEq("explicitness", f.Heat)
	}

	if f.Library != 0 {
		query = query.WhereRaw("library_id in (select id from libraries where id = ? or parent_id = ?)", f.Library, f.Library)
		if folder := cleanFolder(f.Folder); folder != "" {
			query = query.WhereLike("path", escapeLike(folder)+"/%", true)
		}
	}
	if f.Studio != 0 {
		query = query.WhereEq("studio_id", f.Studio)
	}
	if f.Tag != 0 {
		query = query.WhereHas("tags", func(q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
			return q.WhereEq("tags.id", f.Tag)
		})
	}
	if f.Creator != 0 {
		query = query.WhereHas("creators", func(q *model.Builder[models.Creator]) *model.Builder[models.Creator] {
			return q.WhereEq("creators.id", f.Creator)
		})
	}
	if f.Liked {
		query = query.WhereRaw("exists (select 1 from favorites f where f.media_item_id = media_items.id and f.user_id = ?)", f.Viewer)
	}
	if f.List != 0 {
		query = query.WhereRaw(
			"exists (select 1 from list_items li join lists l on l.id = li.list_id where li.media_item_id = media_items.id and l.id = ? and l.user_id = ?)",
			f.List, f.Viewer,
		)
	}
	if f.Collection != 0 {
		query = query.WhereRaw(
			`exists (select 1 from collection_items ci join collections c on c.id = ci.collection_id
				where ci.media_item_id = media_items.id and c.id = ?
				and (c.user_id = ? or exists (select 1 from collection_shares s where s.collection_id = c.id and s.user_id = ?)))`,
			f.Collection, f.Viewer, f.Viewer,
		)
	}
	if f.Rating > 0 {
		// Ratings are stored out of 100 and shown as rounded stars, so four stars starts at 70.
		query = query.WhereGe("rating", f.Rating*20-10)
	}

	if term := strings.TrimSpace(f.Q); term != "" {
		pattern := "%" + escapeLike(term) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.MediaItem]) *model.Builder[models.MediaItem] {
			return q.WhereLike("title", pattern, false).
				OrWhereLike("path", pattern, false).
				OrWhereHas("tags", func(q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
					return q.WhereLike("name", pattern, false)
				}).
				OrWhereHas("creators", func(q *model.Builder[models.Creator]) *model.Builder[models.Creator] {
					return q.WhereGroup(func(q *model.Builder[models.Creator]) *model.Builder[models.Creator] {
						return q.WhereLike("name", pattern, false).
							OrWhereHas("aliases", func(q *model.Builder[models.CreatorAlias]) *model.Builder[models.CreatorAlias] {
								return q.WhereLike("alias", pattern, false)
							})
					})
				}).
				OrWhereHas("studio", func(q *model.Builder[models.Studio]) *model.Builder[models.Studio] {
					return q.WhereLike("name", pattern, false)
				})
		})
	}

	return query
}

// Page fetches one page of the grid in the chosen order. Newest and oldest page by cursor so items
// that arrive mid-scroll never repeat; the other orders aren't unique or non-null, so they page by offset.
func (f MediaFilters) Page(ctx context.Context, page pagination.Page) (any, error) {
	query := f.Query().With("creators")

	switch f.Sort {
	case "oldest":
		return query.OrderBy("id").CursorPaginate(ctx, page)
	case "taken":
		query = query.OrderByRaw("coalesce(date, modified_at) desc").Latest("id")
	case "rating":
		query = query.OrderByRaw("rating desc nulls last").Latest("id")
	case "longest":
		query = query.OrderByRaw("duration_ms desc nulls last").Latest("id")
	case "largest":
		query = query.Latest("size").Latest("id")
	case "random":
		// A seed from the page keeps the shuffle stable while scrolling, so pages don't overlap.
		query = query.OrderByRaw("md5(media_items.id::text || ?)", f.Seed).Latest("id")
	default:
		return query.Latest("id").CursorPaginate(ctx, page)
	}

	return query.SimplePaginate(ctx, page)
}

func escapeLike(term string) string {
	return strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(term)
}

// ReadMediaFilters reads a grid's filters from the query string, for the signed-in person.
func ReadMediaFilters(r *web.Request) (MediaFilters, error) {
	filters, err := r.Query[MediaFilters]()
	if err != nil {
		return filters, err
	}
	if user := models.CurrentUser(r); user != nil {
		filters.Viewer = user.ID
	}

	return filters, nil
}
