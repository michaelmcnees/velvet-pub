package redgifssaves

import (
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/following"
	"app/jobs"
)

// Store queues a post's download into the library chosen for RedGIFs.
func Store(r *web.Request) *web.Response {
	post, err := following.FollowedPost(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	if settings.LibraryID == nil {
		inertia.Flash(r, "status", "Choose where RedGIFs saves go in Manage › RedGIFs first.")
		return web.Back()
	}
	if post.MediaItemID == nil {
		if _, err := queue.Dispatch(r, jobs.SaveRedgifsPost{PostID: post.ID}); err != nil {
			return web.Fail(err)
		}
	}
	inertia.Flash(r, "status", "Saving to your library. It shows up once it's downloaded.")

	return web.Back()
}
