package media

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	item, err := model.Query[models.MediaItem]().With("library", "studio", "tags", "creators").Find(r, r.PathValue("item"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewMediaItem(&item)); err != nil {
		return web.Fail(err)
	}

	// The viewer carries the grid's filters, so swiping stays within the creator, tag or search it
	// was opened from. Steps follow upload order; the oldest-first grid steps forwards instead.
	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	forward, backward := "<", ">"
	if filters.Sort == "oldest" {
		forward, backward = ">", "<"
	}

	next, err := neighbour(r, filters, item.ID, forward)
	if err != nil {
		return web.Fail(err)
	}
	previous, err := neighbour(r, filters, item.ID, backward)
	if err != nil {
		return web.Fail(err)
	}

	nearby := []Nearby{}
	for _, near := range []*models.MediaItem{next, previous} {
		if near != nil {
			nearby = append(nearby, Nearby{ID: near.ID, Kind: near.Kind, Size: near.Size})
		}
	}

	return inertia.Render("Media/Show", inertia.Props{
		"item":     item,
		"title":    item.DisplayTitle(),
		"previous": idOf(previous),
		"next":     idOf(next),
		"nearby":   nearby,
		"favorite": inertia.Lazy(func(ctx context.Context) (bool, error) {
			return db.Table("favorites").WhereEq("user_id", filters.Viewer).WhereEq("media_item_id", item.ID).Exists(ctx)
		}),
		"collections": inertia.Lazy(func(ctx context.Context) ([]ListChoice, error) {
			return db.Table("collections as c").
				SelectRaw("c.id, c.name, exists (select 1 from collection_items ci where ci.collection_id = c.id and ci.media_item_id = ?) as has", item.ID).
				WhereNull("c.smart_filters").
				WhereGroup(func(q *db.Query) *db.Query {
					return q.WhereEq("c.user_id", filters.Viewer).
						OrWhereRaw("exists (select 1 from collection_shares s where s.collection_id = c.id and s.user_id = ? and s.permission in ('contribute', 'manage'))", filters.Viewer)
				}).
				OrderBy("c.name").
				Get[ListChoice](ctx)
		}),
		"lists": inertia.Lazy(func(ctx context.Context) ([]ListChoice, error) {
			return db.Table("lists as l").
				SelectRaw("l.id, l.name, exists (select 1 from list_items li where li.list_id = l.id and li.media_item_id = ?) as has", item.ID).
				WhereEq("l.user_id", filters.Viewer).
				OrderBy("l.name").
				Get[ListChoice](ctx)
		}),
	})
}

// ListChoice is one of the viewer's lists in the "add to list" sheet, and whether this item is on it.
type ListChoice struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Has  bool   `json:"has"`
}

// Nearby describes the items a step away, so the viewer can load them before they're shown.
type Nearby struct {
	ID   int64            `json:"id"`
	Kind models.MediaKind `json:"kind"`
	Size int64            `json:"size"`
}

func idOf(item *models.MediaItem) *int64 {
	if item == nil {
		return nil
	}

	return &item.ID
}

func neighbour(r *web.Request, filters actions.MediaFilters, id int64, op string) (*models.MediaItem, error) {
	query := filters.Query().Where("id", op, id)
	if op == "<" {
		query = query.Latest("id")
	} else {
		query = query.OrderBy("id")
	}

	items, err := query.Limit(1).Get(r)
	if err != nil || len(items) == 0 {
		return nil, err
	}

	return &items[0], nil
}

type DetailsForm struct {
	Title    string   `json:"title"`
	Details  string   `json:"details"`
	Date     string   `json:"date"`
	Rating   int      `json:"rating"`
	Studio   string   `json:"studio"`
	Creators []string `json:"creators"`
	Tags     []string `json:"tags"`
	// Explicitness is "auto" to let the classifier decide, a level to pin it, or empty to leave it.
	Explicitness string `json:"explicitness"`
}

func (f *DetailsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Details, rule.Max(10000)),
		rule.Field(&f.Date, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Rating, rule.Between(0, 5)),
		rule.Field(&f.Studio, rule.Max(255)),
		rule.Field(&f.Creators, rule.Max(50), rule.Each(rule.Max(255))),
		rule.Field(&f.Tags, rule.Max(200), rule.Each(rule.Max(255))),
		rule.Field(&f.Explicitness, rule.In("", "auto", models.Clothed, models.Suggestive, models.Nude, models.Explicit)),
	)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	item, err := model.FromRoute[models.MediaItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DetailsForm]()
	if err != nil {
		return web.Fail(err)
	}

	details := actions.Details{
		Title:        form.Title,
		Details:      form.Details,
		Rating:       form.Rating,
		Studio:       form.Studio,
		Creators:     form.Creators,
		Tags:         form.Tags,
		Explicitness: form.Explicitness,
	}
	if form.Date != "" {
		date, err := time.Parse(time.DateOnly, form.Date)
		if err != nil {
			return web.Fail(err)
		}
		details.Date = &date
	}

	if err := actions.UpdateDetails(r, &item, details); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
