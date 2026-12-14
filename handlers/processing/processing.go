package processing

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	overview, err := actions.ProcessingOverview(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Processing/Index", inertia.Props{"processing": overview})
}
