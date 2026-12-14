package wishmatches

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Match struct {
	ID       int64  `json:"id"`
	Category string `json:"category"`
	Text     string `json:"text"`
	Both     bool   `json:"both"`
}

type Search struct {
	With int64 `json:"with"`
}

// Index shows only where two people's answers meet: both yes, or yes and maybe. A no, and
// anything one of them hasn't answered, stays hidden so nobody learns what the other turned down.
func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r).ID
	partners, err := model.Query[models.User]().WhereRaw("id <> ?", me).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"partners": partners, "partner": nil, "matches": []Match{}, "theirs": 0}
	if len(partners) == 0 {
		return inertia.Render("Games/Matches", props)
	}

	partner := partners[0]
	for _, p := range partners {
		if p.ID == search.With {
			partner = p
		}
	}
	matches, err := db.Select[Match](r, `select w.id, w.category, w.text, (mine.answer = 'yes' and theirs.answer = 'yes') as both
		from wishes w
		join wish_answers mine on mine.wish_id = w.id and mine.user_id = ? and mine.answer in ('yes', 'maybe')
		join wish_answers theirs on theirs.wish_id = w.id and theirs.user_id = ? and theirs.answer in ('yes', 'maybe')
		order by 4 desc, w.category, w.id`, me, partner.ID)
	if err != nil {
		return web.Fail(err)
	}
	theirs, err := db.SelectOne[int](r, "select count(*) from wish_answers where user_id = ?", partner.ID)
	if err != nil {
		return web.Fail(err)
	}

	props["partner"] = partner
	props["matches"] = matches
	props["theirs"] = theirs

	return inertia.Render("Games/Matches", props)
}
