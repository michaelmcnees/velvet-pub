package toylookups

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

type Lookup struct {
	URL string `json:"url"`
}

// Index reads a shop's product page so the toy form can fill itself in.
func Index(r *web.Request) *web.Response {
	lookup, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	page, _, err := actions.ParseBookmarkURL(lookup.URL)
	if err != nil {
		return web.JSON(map[string]string{"error": err.Error()}).WithStatus(http.StatusUnprocessableEntity)
	}
	details, err := actions.LookUpToy(r, page)
	if err != nil {
		return web.JSON(map[string]string{"error": "That shop didn't answer. Fill it in by hand, or try again later."}).WithStatus(http.StatusBadGateway)
	}

	return web.JSON(details)
}
