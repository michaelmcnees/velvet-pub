package following

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Filters narrow the feed to one follow or one shape.
type Filters struct {
	Follow int64  `json:"follow"`
	Shape  string `json:"shape"`
}

// Posts is the person's feed: posts from the profiles, tags and niches they follow, newest first.
func Posts(r *web.Request, filters Filters) *model.Builder[models.RedgifsPost] {
	return feed(r, filters).Latest("posted_at").Latest("id")
}

func feed(r *web.Request, filters Filters) *model.Builder[models.RedgifsPost] {
	user := models.CurrentUser(r).ID
	query := model.Query[models.RedgifsPost]()
	if filters.Follow > 0 {
		query = query.WhereRaw("exists (select 1 from redgifs_follow_post fp join redgifs_follows f on f.id = fp.follow_id where fp.post_id = redgifs_posts.id and f.user_id = ? and f.id = ?)", user, filters.Follow)
	} else {
		query = query.WhereRaw("exists (select 1 from redgifs_follow_post fp join redgifs_follows f on f.id = fp.follow_id where fp.post_id = redgifs_posts.id and f.user_id = ?)", user)
	}
	switch filters.Shape {
	case "vertical":
		query = query.WhereRaw("height > width")
	case "horizontal":
		query = query.WhereRaw("width >= height")
	}

	return query
}

func ReadFilters(r *web.Request) (Filters, error) {
	filters, err := r.Query[Filters]()
	if filters.Shape != "vertical" && filters.Shape != "horizontal" {
		filters.Shape = ""
	}

	return filters, err
}

func Index(r *web.Request) *web.Response {
	filters, err := ReadFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	follows, err := model.Query[models.RedgifsFollow]().WhereEq("user_id", models.CurrentUser(r).ID).OrderBy("kind").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Following/Index", inertia.Props{
		"filters": filters,
		"follows": follows,
		"canSave": settings.LibraryID != nil,
		"posts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return Posts(r, filters).CursorPaginate(ctx, r.Page(36))
		}),
	})
}

// Reel plays the feed full screen, one post per swipe, from the newest.
func Reel(r *web.Request) *web.Response {
	filters, err := ReadFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	query := Posts(r, filters)

	return inertia.Render("Following/Reel", inertia.Props{
		"filters": filters,
		"canSave": settings.LibraryID != nil,
		"posts": inertia.Scroll(func(ctx context.Context) (any, error) {
			return query.CursorPaginate(ctx, r.Page(10))
		}),
	})
}

// FollowedPost finds a post in the person's own feed.
func FollowedPost(r *web.Request) (models.RedgifsPost, error) {
	return Posts(r, Filters{}).Find(r, r.PathValue("post"))
}

// Show plays one post, with the posts either side of it in the feed to step to.
func Show(r *web.Request) *web.Response {
	filters, err := ReadFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	post, err := FollowedPost(r)
	if err != nil {
		return web.Fail(err)
	}
	previous, err := neighbour(r, feed(r, filters).WhereRaw("(posted_at, id) > (?, ?)", post.PostedAt, post.ID).OrderBy("posted_at").OrderBy("id"))
	if err != nil {
		return web.Fail(err)
	}
	next, err := neighbour(r, feed(r, filters).WhereRaw("(posted_at, id) < (?, ?)", post.PostedAt, post.ID).Latest("posted_at").Latest("id"))
	if err != nil {
		return web.Fail(err)
	}
	following, err := db.Table("redgifs_follows").WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("kind", models.FollowCreator).
		WhereRaw("lower(name) = lower(?)", post.UserName).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Following/Show", inertia.Props{
		"post":      post,
		"previous":  previous,
		"next":      next,
		"following": following,
		"canSave":   settings.LibraryID != nil,
	})
}

func neighbour(r *web.Request, query *model.Builder[models.RedgifsPost]) (*int64, error) {
	post, err := query.First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &post.ID, nil
}
