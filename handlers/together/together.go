package together

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Index is the couple's corner: the latest diary entries, with games and toys alongside.
func Index(r *web.Request) *web.Response {
	recent, err := model.Query[models.DiaryEntry]().
		WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID).
		With("user", "media").
		Latest("happened_on").Latest("id").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	locked := actions.DiaryLocked(r)
	if locked {
		recent = []models.DiaryEntry{}
	}

	toys, err := model.Query[models.Toy]().
		WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID).
		WhereEq("wishlist", false).
		OrderByRaw("last_used_on desc nulls last").OrderBy("name").
		Limit(8).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	upcoming, err := model.Query[models.DateNight]().
		WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID).
		WhereRaw("planned_on >= ?", date.Now(r).Format(time.DateOnly)).
		OrderBy("planned_on").
		Limit(2).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Together/Index", inertia.Props{"diaryLocked": locked, "recent": recent, "toys": toys, "dates": upcoming})
}
