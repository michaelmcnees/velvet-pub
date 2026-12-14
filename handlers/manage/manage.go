package manage

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index gathers the rarely needed upkeep tools in one place, away from the main navigation.
func Index(r *web.Request) *web.Response {
	trashed, err := model.Query[models.MediaItem]().WhereNotNull("trashed_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Manage/Index", inertia.Props{"trashed": trashed})
}
