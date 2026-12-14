package toyphotos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	toy, err := model.FromRoute[models.Toy](r, "toy")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewToy(&toy)); err != nil {
		return web.Fail(err)
	}
	if toy.PhotoPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(actions.CachePath(r, *toy.PhotoPath)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "private, no-cache")
}
