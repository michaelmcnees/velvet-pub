package roulettespins

import (
	"database/sql"
	"errors"
	"math/rand/v2"
	"net/url"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/roulette"
	"app/models"
)

// Show spins with the person's last choice: a shuffled reel, or for long form a single video,
// since nobody works through a playlist of those. With no choice yet it asks for one.
func Show(r *web.Request) *web.Response {
	choice, err := roulette.Saved(r)
	if err != nil {
		return web.Fail(err)
	}
	if choice == nil {
		return web.RedirectRoute("roulette.show")
	}

	query := url.Values{"sort": {"random"}, "seed": {strconv.FormatUint(rand.Uint64()%1e9, 36)}, "roulette": {"1"}}
	for key, value := range map[string]string{"show": choice.Show, "length": choice.Length, "shape": choice.Shape, "heat": choice.Heat} {
		if value != "" {
			query.Set(key, value)
		}
	}

	if choice.Length != "long" {
		return web.Redirect("/reel?" + query.Encode())
	}

	filters := actions.MediaFilters{Show: choice.Show, Length: choice.Length, Shape: choice.Shape, Heat: choice.Heat, Viewer: models.CurrentUser(r).ID}
	pick, err := filters.Query().OrderByRaw("random()").First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return web.RedirectRoute("roulette.show").With("status", "Nothing matches those choices yet. Try something else.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/media/" + strconv.FormatInt(pick.ID, 10) + "?" + query.Encode())
}
