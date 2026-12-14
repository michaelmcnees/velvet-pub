package redgifsthumbnails

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/following"
)

func Show(r *web.Request) *web.Response {
	post, err := following.FollowedPost(r)
	if err != nil {
		return web.Fail(err)
	}
	if post.ThumbnailPath == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(actions.CachePath(r, *post.ThumbnailPath)).
		WithHeader("Content-Type", "image/webp").
		WithHeader("Cache-Control", "private, max-age=604800")
}
