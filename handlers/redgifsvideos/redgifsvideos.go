package redgifsvideos

import (
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/following"
)

// Show relays a post's video from RedGIFs, ranges included, so it plays in Velvet's own player.
func Show(r *web.Request) *web.Response {
	post, err := following.FollowedPost(r)
	if err != nil {
		return web.Fail(err)
	}
	upstream, err := actions.OpenRedgifsVideo(r, &post, r.Header.Get("Range"))
	if err != nil {
		slog.WarnContext(r, "redgifs video unavailable", "post", post.RedgifsID, "error", err)
		return web.Abort(http.StatusBadGateway)
	}

	res := web.Stream(func(w io.Writer) error {
		defer upstream.Body.Close()
		_, err := io.Copy(w, upstream.Body)
		return err
	}).WithStatus(upstream.StatusCode).
		WithHeader("Content-Type", "video/mp4").
		WithHeader("Accept-Ranges", "bytes").
		WithHeader("Cache-Control", "private, max-age=3600")
	for _, header := range []string{"Content-Length", "Content-Range"} {
		if value := upstream.Header.Get(header); value != "" {
			res = res.WithHeader(header, value)
		}
	}

	return res
}
