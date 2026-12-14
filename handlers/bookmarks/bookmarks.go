package bookmarks

import (
	"context"
	"log/slog"
	"os"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Search struct {
	Q string `json:"q"`
}

type NewBookmark struct {
	URL string `json:"url"`
}

func (f *NewBookmark) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.URL, rule.Required, rule.Max(2048)))
}

type BookmarkDetails struct {
	Title    string   `json:"title"`
	Notes    *string  `json:"notes"`
	Tags     []string `json:"tags"`
	Creators []string `json:"creators"`
	Private  bool     `json:"private"`
}

func (f *BookmarkDetails) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(300)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.Tags, rule.Max(50), rule.Each(rule.Max(100))),
		rule.Field(&f.Creators, rule.Max(20), rule.Each(rule.Max(200))),
	)
}

func visible(r *web.Request) *model.Builder[models.Bookmark] {
	return model.Query[models.Bookmark]().WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID)
}

func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	query := visible(r).With("tags", "creators")
	if term := strings.TrimSpace(search.Q); term != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(term) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Bookmark]) *model.Builder[models.Bookmark] {
			return q.WhereLike("title", pattern, false).
				OrWhereLike("notes", pattern, false).
				OrWhereLike("url", pattern, false).
				OrWhereHas("tags", func(q *model.Builder[models.Tag]) *model.Builder[models.Tag] {
					return q.WhereLike("name", pattern, false)
				}).
				OrWhereHas("creators", func(q *model.Builder[models.Creator]) *model.Builder[models.Creator] {
					return q.WhereLike("name", pattern, false)
				})
		})
	}

	return inertia.Render("Bookmarks/Index", inertia.Props{
		"search": search,
		"bookmarks": inertia.Scroll(func(ctx context.Context) (any, error) {
			return query.Latest("id").CursorPaginate(ctx, r.Page(36))
		}),
	})
}

// Store saves a link straight away, filling in what the page says about itself. A page that can't
// be read still saves, as a plain link to fill in by hand.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBookmark]()
	if err != nil {
		return web.Fail(err)
	}
	link, site, err := actions.ParseBookmarkURL(form.URL)
	if err != nil {
		return web.Invalid("url", err.Error()+".")
	}

	bookmark := models.Bookmark{UserID: models.CurrentUser(r).ID, URL: link.String(), Site: site, Title: site, Private: true}
	page, readErr := actions.ReadPage(r, link)
	if readErr != nil {
		slog.InfoContext(r, "bookmark page unreadable", "site", site, "error", readErr)
	}
	if page.Title != "" {
		bookmark.Title = page.Title
	}
	if page.Embed != "" {
		bookmark.EmbedURL = &page.Embed
	}
	if err := model.Create(r, &bookmark); err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveBookmarkThumbnail(r, &bookmark, page.Image); err != nil {
		slog.InfoContext(r, "bookmark preview unavailable", "site", site, "error", err)
	}

	if readErr != nil {
		inertia.Flash(r, "status", site+" wouldn't share its details, so add a title and notes yourself.")
	}

	return web.RedirectRoute("bookmarks.show", "bookmark", bookmark.ID)
}

func Show(r *web.Request) *web.Response {
	bookmark, err := model.Query[models.Bookmark]().With("tags", "creators", "user").Find(r, r.PathValue("bookmark"))
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewBookmark(&bookmark)); err != nil {
		return web.Fail(err)
	}
	canDelete, err := auth.Can(r, models.DeleteBookmark(&bookmark))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bookmarks/Show", inertia.Props{
		"bookmark":  bookmark,
		"thumbnail": bookmark.ThumbnailPath != nil,
		"canDelete": canDelete,
	})
}

func Update(r *web.Request) *web.Response {
	bookmark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditBookmark(&bookmark)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BookmarkDetails]()
	if err != nil {
		return web.Fail(err)
	}

	bookmark.Title = strings.TrimSpace(form.Title)
	bookmark.Notes = form.Notes
	// Only the person who saved a bookmark decides whether others see it.
	if bookmark.UserID == models.CurrentUser(r).ID {
		bookmark.Private = form.Private
	}
	if err := model.Save(r, &bookmark); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetBookmarkNames(r, &bookmark, form.Tags, form.Creators); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Saved.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	bookmark, err := model.FromRoute[models.Bookmark](r, "bookmark")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteBookmark(&bookmark)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &bookmark); err != nil {
		return web.Fail(err)
	}
	if bookmark.ThumbnailPath != nil {
		_ = os.Remove(actions.CachePath(r, *bookmark.ThumbnailPath))
	}

	inertia.Flash(r, "status", "Removed the bookmark.")

	return web.RedirectRoute("bookmarks.index")
}
