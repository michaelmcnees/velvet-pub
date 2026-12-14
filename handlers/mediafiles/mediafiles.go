package mediafiles

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	item, err := model.Query[models.MediaItem]().With("library").Find(r, r.PathValue("item"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewMediaItem(&item)); err != nil {
		return web.Fail(err)
	}
	if item.MissingAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(actions.MediaFilePath(&item)).WithHeader("Cache-Control", "private, max-age=86400")
}
