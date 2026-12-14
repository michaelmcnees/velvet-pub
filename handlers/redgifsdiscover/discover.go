package redgifsdiscover

import (
	"context"
	"log/slog"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Found is one shelf of Discover. RedGIFs can be slow or unreachable, so a shelf that
// couldn't load says so rather than failing the page.
type Found[T any] struct {
	Items  []T  `json:"items"`
	Failed bool `json:"failed"`
}

func shelf[T any](query string, find func(context.Context, string) ([]T, error)) *inertia.Prop {
	return inertia.Defer(func(ctx context.Context) (Found[T], error) {
		items, err := find(ctx, query)
		if err != nil {
			slog.WarnContext(ctx, "redgifs discover unavailable", "error", err)
			return Found[T]{Items: []T{}, Failed: true}, nil
		}

		return Found[T]{Items: items}, nil
	}, "redgifs")
}

type Search struct {
	Q string `json:"q"`
}

// Index browses RedGIFs from inside Velvet: niches, profiles, tags and posts matching a search,
// or what's popular when nothing's been searched.
func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := strings.Join(strings.Fields(search.Q), " ")
	if len(query) > 100 {
		query = query[:100]
	}
	follows, err := userFollows(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Following/Discover", inertia.Props{
		"query":    query,
		"follows":  follows,
		"canSave":  settings.LibraryID != nil,
		"niches":   shelf(query, actions.DiscoverNiches),
		"creators": shelf(query, actions.DiscoverCreators),
		"tags":     shelf(query, actions.DiscoverTags),
		"gifs":     shelf(query, actions.DiscoverGifs),
	})
}

// Show previews a profile, tag or niche's latest posts before following it.
func Show(r *web.Request) *web.Response {
	kind := r.PathValue("kind")
	if kind != models.FollowCreator && kind != models.FollowTag && kind != models.FollowNiche {
		return web.Abort(404)
	}
	name, ok := actions.NormalizeRedgifsFollow(kind, r.PathValue("name"))
	if !ok {
		return web.Abort(404)
	}
	follows, err := userFollows(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Following/Peek", inertia.Props{
		"kind":    kind,
		"name":    name,
		"follows": follows,
		"canSave": settings.LibraryID != nil,
		"gifs": shelf(name, func(ctx context.Context, name string) ([]actions.DiscoveredGif, error) {
			return actions.PeekRedgifs(ctx, kind, name)
		}),
	})
}

func userFollows(r *web.Request) ([]models.RedgifsFollow, error) {
	return model.Query[models.RedgifsFollow]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("name").Get(r)
}
