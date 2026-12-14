package redgifsclipsaves

import (
	"log/slog"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

// Store saves a post found in Discover into the library chosen for RedGIFs.
func Store(r *web.Request) *web.Response {
	id := r.PathValue("gif")
	if !actions.ValidRedgifsID(id) {
		return web.Abort(http.StatusNotFound)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	if settings.LibraryID == nil {
		inertia.Flash(r, "status", "Choose where RedGIFs saves go in Manage › RedGIFs first.")
		return web.Back()
	}
	post, err := actions.RecordRedgifsGif(r, id)
	if err != nil {
		slog.WarnContext(r, "redgifs post unavailable", "post", id, "error", err)
		inertia.Flash(r, "status", "RedGIFs didn't answer. Try again in a moment.")
		return web.Back()
	}
	if post.MediaItemID == nil {
		if _, err := queue.Dispatch(r, jobs.SaveRedgifsPost{PostID: post.ID, RedgifsID: post.RedgifsID}); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", "Saving to your library. It shows up once it's downloaded.")

	return web.Back()
}
