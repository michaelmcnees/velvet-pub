package mediaidentifications

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

// Store looks a video up on StashDB again, filling in whatever is still empty.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}
	item, err := model.FromRoute[models.MediaItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	library, err := model.Find[models.Library](r, item.LibraryID)
	if err != nil {
		return web.Fail(err)
	}
	if item.Kind != models.MediaVideo || library.Kind != models.LibraryGeneral {
		return web.Abort(404)
	}
	if actions.StashDBKey(r) == "" {
		inertia.Flash(r, "status", "Add a StashDB API key in Manage › Whisparr first.")
		return web.Back()
	}

	if _, err := db.Table("media_items").WhereEq("id", item.ID).Update(r, db.Values{"identified_at": nil}); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.IdentifyMedia{IDs: []int64{item.ID}}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Looking this up on StashDB. Anything it finds fills in empty details.")

	return web.Back()
}
