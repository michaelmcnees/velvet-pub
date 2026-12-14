package bookmarkthumbnails

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	bookmark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewBookmark(&bookmark)); err != nil {
		return web.Fail(err)
	}
	if bookmark.ThumbnailPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(actions.CachePath(r, *bookmark.ThumbnailPath)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "private, max-age=86400")
}
