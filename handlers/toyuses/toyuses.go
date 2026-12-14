package toyuses

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Store marks a shared toy as used today, which either partner may do.
func Store(r *web.Request) *web.Response {
	toy, err := model.FromRoute[models.Toy](r, "toy")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewToy(&toy)); err != nil {
		return web.Fail(err)
	}
	if toy.Wishlist {
		return web.Back()
	}

	today := date.Now(r)
	toy.LastUsedOn = &today
	if err := model.Save(r, &toy); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
