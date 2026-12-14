package redgifsimages

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

// Show relays a RedGIFs thumbnail or avatar, so browsing RedGIFs goes through Velvet.
func Show(r *web.Request) *web.Response {
	upstream, err := actions.OpenRedgifsImage(r, r.URL.Query().Get("src"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if upstream.StatusCode != http.StatusOK {
		upstream.Body.Close()
		return web.Abort(http.StatusNotFound)
	}

	return web.Stream(func(w io.Writer) error {
		defer upstream.Body.Close()
		_, err := io.Copy(w, io.LimitReader(upstream.Body, 10<<20))
		return err
	}).WithHeader("Content-Type", imageType(upstream.Header.Get("Content-Type"))).
		WithHeader("Cache-Control", "private, max-age=86400")
}

func imageType(declared string) string {
	switch declared {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "image/avif":
		return declared
	}

	return "image/jpeg"
}
