package wishes

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AnsweredWish struct {
	ID       int64   `json:"id"`
	Category string  `json:"category"`
	Text     string  `json:"text"`
	Mine     bool    `json:"mine"`
	Answer   *string `json:"answer"`
}

// Index is the whole list with the signed-in person's own answers, and nobody else's.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r).ID
	wishes, err := db.Select[AnsweredWish](r, `select w.id, w.category, w.text, coalesce(w.user_id = ?, false) as mine, a.answer
		from wishes w left join wish_answers a on a.wish_id = w.id and a.user_id = ?
		order by w.id`, user, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Wishes", inertia.Props{"wishes": wishes})
}

type NewWish struct {
	Category string `json:"category"`
	Text     string `json:"text"`
}

func (f *NewWish) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.Max(40)),
		rule.Field(&f.Text, rule.Required, rule.Max(200)),
	)
}

// Store adds an idea to the shared list. It says nothing about who wants it until both answer.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewWish]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	wish := models.Wish{Category: strings.TrimSpace(form.Category), Text: strings.TrimSpace(form.Text), UserID: &user}
	if err := model.Create(r, &wish); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy removes an idea its author added, along with every answer to it.
func Destroy(r *web.Request) *web.Response {
	wish, err := model.FromRoute[models.Wish](r, "wish")
	if err != nil {
		return web.Fail(err)
	}
	if wish.UserID == nil || *wish.UserID != models.CurrentUser(r).ID {
		return web.Abort(403)
	}
	if err := model.Delete(r, &wish); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
