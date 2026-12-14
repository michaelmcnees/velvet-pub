package reel

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Index plays a grid's items full screen, one after another, in the grid's own order.
func Index(r *web.Request) *web.Response {
	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	favorites, err := db.Table("favorites").WhereEq("user_id", models.CurrentUser(r).ID).Pluck[int64](r, "media_item_id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Media/Reel", inertia.Props{
		"filters":   filters,
		"favorites": favorites,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return filters.Page(ctx, r.Page(12))
		}),
	})
}
