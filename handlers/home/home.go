package home

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	libraries, err := model.Query[models.Library]().WhereNull("parent_id").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	shelf, err := actions.Shelf(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"shelf":        shelf,
		"filters":      filters,
		"hasLibraries": len(libraries) > 0,
		"libraries":    libraries,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return filters.Page(ctx, r.Page(48))
		}),
	})
}
