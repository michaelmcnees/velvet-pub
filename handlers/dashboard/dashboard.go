package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// PartnerNews is what someone else did in the games lately. It counts answers and never says what they were.
type PartnerNews struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Answered   int    `json:"answered"`
	NewMatches int    `json:"new_matches"`
}

const recently = 7 * 24 * time.Hour

func Show(r *web.Request) *web.Response {
	me := models.CurrentUser(r).ID
	since := date.Now(r).Add(-recently)

	shelf, err := actions.Shelf(r, actions.MediaFilters{})
	if err != nil {
		return web.Fail(err)
	}
	latest, err := actions.MediaFilters{Viewer: me}.Query().Latest("id").Limit(12).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	added, err := actions.MediaFilters{Viewer: me}.Query().WhereRaw("created_at >= ?", since).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	partners, err := db.Select[PartnerNews](r, `select u.id, u.name,
			(select count(*) from wish_answers a where a.user_id = u.id and a.updated_at >= ?) as answered,
			(select count(*) from wish_answers mine
				join wish_answers theirs on theirs.wish_id = mine.wish_id and theirs.user_id = u.id
				where mine.user_id = ? and mine.answer in ('yes', 'maybe') and theirs.answer in ('yes', 'maybe')
				and greatest(mine.updated_at, theirs.updated_at) >= ?) as new_matches
		from users u where u.id <> ? order by u.name`, since, me, since, me)
	if err != nil {
		return web.Fail(err)
	}
	unanswered, err := db.SelectOne[int](r, `select count(*) from wishes w
		where not exists (select 1 from wish_answers a where a.wish_id = w.id and a.user_id = ?)`, me)
	if err != nil {
		return web.Fail(err)
	}

	sales, err := model.Query[models.Toy]().
		WhereRaw("(not private or user_id = ?)", me).
		WhereEq("wishlist", true).
		WhereRaw("price_dropped_at >= ?", date.Now(r).Add(-2*recently)).
		Latest("price_dropped_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	diary, err := model.Query[models.DiaryEntry]().
		With("user").
		WhereEq("private", false).
		WhereRaw("user_id <> ? and created_at >= ?", me, since).
		Latest("created_at").
		Limit(3).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if actions.DiaryLocked(r) {
		diary = []models.DiaryEntry{}
	}

	dates, err := model.Query[models.DateNight]().
		WhereRaw("(not private or user_id = ?)", me).
		WhereRaw("planned_on >= ?", date.Now(r).Format(time.DateOnly)).
		OrderBy("planned_on").
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	checks, err := actions.SelfCheckStatuses(r, me)
	if err != nil {
		return web.Fail(err)
	}

	// The same card shows all day, then another tomorrow.
	prompts, err := model.Query[models.PromptCard]().
		OrderByRaw("md5(id::text || ?)", date.Now(r).Format(time.DateOnly)).
		Limit(1).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"checks":     checks,
		"prompts":    prompts,
		"dates":      dates,
		"shelf":      shelf,
		"latest":     latest,
		"added":      added,
		"partners":   partners,
		"unanswered": unanswered,
		"sales":      sales,
		"diary":      diary,
	})
}
