package lists

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ListForm struct {
	Name string `json:"name"`
	// Items added from the viewer or a selection go straight in.
	MediaItemIDs []int64 `json:"media_item_ids"`
}

func (f *ListForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.MediaItemIDs, rule.Max(1000), rule.Each(model.Exists[models.MediaItem]())),
	)
}

// Card is a list on the lists page, with its newest visible item as the cover.
type Card struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Items   int    `json:"items"`
	CoverID *int64 `json:"cover_id"`
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	lists, err := db.Table("lists as l").
		LeftJoin("list_items as li", "li.list_id", "=", "l.id").
		SelectRaw("l.id, l.name, count(li.id) as items, max(li.media_item_id) as cover_id").
		WhereEq("l.user_id", user.ID).
		GroupBy("l.id", "l.name").
		OrderBy("l.name").
		Get[Card](r)
	if err != nil {
		return web.Fail(err)
	}

	favorites, err := db.Table("favorites").
		SelectRaw("count(*) as items, max(media_item_id) as cover_id").
		WhereEq("user_id", user.ID).
		First[Card](r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Lists/Index", inertia.Props{"lists": lists, "favorites": favorites})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}

	// Naming a list that already exists adds to it rather than making a twin.
	userID := models.CurrentUser(r).ID
	list, err := model.Query[models.List]().
		WhereEq("user_id", userID).
		WhereRaw("lower(name) = lower(?)", strings.TrimSpace(form.Name)).
		First(r)
	if errors.Is(err, sql.ErrNoRows) {
		list = models.List{UserID: userID, Name: strings.TrimSpace(form.Name)}
		err = model.Create(r, &list)
	}
	if err != nil {
		return web.Fail(err)
	}

	if len(form.MediaItemIDs) > 0 {
		if err := actions.AddToList(r, list.ID, form.MediaItemIDs); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "status", fmt.Sprintf("Added to %s.", list.Name))
		return web.Back()
	}

	return web.RedirectRoute("lists.show", "list", list.ID)
}

func Show(r *web.Request) *web.Response {
	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}

	// Favorites is a list of its own at /lists/favorites.
	var list models.List
	if r.PathValue("list") == "favorites" {
		list = models.List{Name: "Favorites"}
		filters.Liked = true
	} else {
		list, err = model.FromRoute[models.List](r, "list")
		if err != nil {
			return web.Fail(err)
		}
		if err := auth.Authorize(r, models.OwnList(&list)); err != nil {
			return web.Fail(err)
		}
		filters.List = list.ID
	}

	return inertia.Render("Lists/Show", inertia.Props{
		"list":    list,
		"filters": filters,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return filters.Page(ctx, r.Page(48))
		}),
	})
}

func Update(r *web.Request) *web.Response {
	list, err := model.FromRoute[models.List](r, "list")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnList(&list)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}

	list.Name = form.Name
	if err := model.Save(r, &list); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	list, err := model.FromRoute[models.List](r, "list")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnList(&list)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &list); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", list.Name+" was deleted. The photos and videos in it are untouched.")

	return web.RedirectRoute("lists.index")
}
