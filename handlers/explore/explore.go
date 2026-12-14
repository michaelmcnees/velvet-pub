package explore

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index is the library of positions and intimacy guides, with the person's own marks and the
// ones they both want to try.
func Index(r *web.Request) *web.Response {
	me := models.CurrentUser(r).ID
	marks, err := model.Query[models.IntimacyMark]().WhereEq("user_id", me).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	shared, err := sharedWants(r, me, "")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Explore/Index", inertia.Props{"marks": marks, "shared": shared})
}

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")
	if !models.IntimacySlug.MatchString(slug) {
		return web.Abort(404)
	}
	me := models.CurrentUser(r).ID
	marks, err := model.Query[models.IntimacyMark]().WhereEq("user_id", me).WhereEq("slug", slug).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	shared, err := sharedWants(r, me, slug)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Explore/Show", inertia.Props{"slug": slug, "marks": marks, "shared": shared})
}

// sharedWants lists what the person and someone else both want to try. A one-sided want stays secret.
func sharedWants(r *web.Request, me int64, slug string) ([]string, error) {
	return db.Select[string](r, `select distinct mine.slug from intimacy_marks mine
		join intimacy_marks theirs on theirs.slug = mine.slug and theirs.user_id <> mine.user_id and theirs.want
		where mine.user_id = ? and mine.want and (? = '' or mine.slug = ?)
		order by mine.slug`, me, slug, slug)
}
