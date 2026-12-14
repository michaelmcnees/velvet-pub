package redgifsclips

import (
	"io"
	"log/slog"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Show relays a post found in Discover, ranges included, so it plays in Velvet's own player.
func Show(r *web.Request) *web.Response {
	id := r.PathValue("gif")
	if !actions.ValidRedgifsID(id) {
		return web.Abort(http.StatusNotFound)
	}
	upstream, err := actions.OpenRedgifsVideo(r, &models.RedgifsPost{RedgifsID: id}, r.Header.Get("Range"))
	if err != nil {
		slog.WarnContext(r, "redgifs video unavailable", "post", id, "error", err)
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
