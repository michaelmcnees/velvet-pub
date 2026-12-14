package games

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r).ID
	answered, err := db.SelectOne[int](r, "select count(*) from wish_answers where user_id = ?", user)
	if err != nil {
		return web.Fail(err)
	}
	total, err := db.SelectOne[int](r, "select count(*) from wishes")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Index", inertia.Props{"answered": answered, "total": total})
}

// Dice is played entirely on the phone; the page only needs to load.
func Dice(r *web.Request) *web.Response {
	return inertia.Render("Games/Dice", inertia.Props{})
}
