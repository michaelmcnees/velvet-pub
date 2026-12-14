package mediathumbnails

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	item, err := model.Find[models.MediaItem](r, r.PathValue("item"))
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewMediaItem(&item)); err != nil {
		return web.Fail(err)
	}
	if item.ThumbnailPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(actions.CachePath(r, *item.ThumbnailPath)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "private, max-age=604800, immutable")
}
