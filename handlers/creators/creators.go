package creators

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[actions.CatalogueFilters]()
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Catalogue/Index", inertia.Props{
		"kind":    actions.CatalogueCreators,
		"filters": filters,
		"entries": inertia.Scroll(func(ctx context.Context) (any, error) {
			return actions.CataloguePage(ctx, actions.CatalogueCreators, filters, r.Page(60))
		}),
	})
}

func Show(r *web.Request) *web.Response {
	creator, err := model.Query[models.Creator]().With("aliases", "links").Find(r, r.PathValue("creator"))
	if err != nil {
		return web.Fail(err)
	}

	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	filters.Creator = creator.ID

	return inertia.Render("Catalogue/Show", inertia.Props{
		"kind":    actions.CatalogueCreators,
		"subject": creator,
		"filters": filters,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return filters.Page(ctx, r.Page(48))
		}),
	})
}
