package libraryscans

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	folders, err := model.Query[models.Library]().WhereEq("parent_id", library.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, each := range append([]models.Library{library}, folders...) {
		if err := jobs.QueueScan(r, &each); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Scanning "+library.Name+". New files appear as they're processed.")

	return web.RedirectRoute("libraries.index")
}
