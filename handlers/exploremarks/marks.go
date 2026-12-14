package exploremarks

import (
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type MarkForm struct {
	Want  bool `json:"want"`
	Loved bool `json:"loved"`
}

func (f *MarkForm) Rules() validation.Rules {
	return validation.For(f)
}

// Update sets the person's own marks on one position or guide.
func Update(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	if !models.IntimacySlug.MatchString(slug) {
		return web.Abort(404)
	}
	form, err := r.Validate[MarkForm]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r).ID
	if _, err := db.Table("intimacy_marks").WhereEq("user_id", me).WhereEq("slug", slug).Delete(r); err != nil {
		return web.Fail(err)
	}
	if form.Want || form.Loved {
		if _, err := db.Exec(r, `insert into intimacy_marks (user_id, slug, want, loved, created_at, updated_at)
			values (?, ?, ?, ?, now(), now())`, me, slug, form.Want, form.Loved); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
