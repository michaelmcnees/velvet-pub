package collections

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

type CollectionForm struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	// Smart saves Filters instead of a hand-picked set of items.
	Smart        bool                 `json:"smart"`
	Filters      actions.MediaFilters `json:"filters"`
	MediaItemIDs []int64              `json:"media_item_ids"`
}

func (f *CollectionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.MediaItemIDs, rule.Max(1000), rule.Each(model.Exists[models.MediaItem]())),
	)
}

func Index(r *web.Request) *web.Response {
	cards, err := actions.VisibleCollections(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Collections/Index", inertia.Props{"collections": cards})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CollectionForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	name := strings.TrimSpace(form.Name)

	// Adding a selection to a collection you already own by that name fills it rather than making a twin.
	if len(form.MediaItemIDs) > 0 {
		existing, err := model.Query[models.Collection]().
			WhereEq("user_id", user.ID).
			WhereNull("smart_filters").
			WhereRaw("lower(name) = lower(?)", name).
			First(r)
		if err == nil {
			return addItems(r, &existing, form.MediaItemIDs)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return web.Fail(err)
		}
	}

	collection := models.Collection{UserID: user.ID, Name: name}
	if description := strings.TrimSpace(form.Description); description != "" {
		collection.Description = &description
	}
	if form.Smart {
		filters, err := actions.EncodeSmartFilters(form.Filters)
		if err != nil {
			return web.Fail(err)
		}
		collection.SmartFilters = &filters
	}
	if err := model.Create(r, &collection); err != nil {
		return web.Fail(err)
	}

	if len(form.MediaItemIDs) > 0 && !form.Smart {
		return addItems(r, &collection, form.MediaItemIDs)
	}

	return web.RedirectRoute("collections.show", "collection", collection.ID)
}

func addItems(r *web.Request, collection *models.Collection, ids []int64) *web.Response {
	if err := actions.AddToCollection(r, collection, ids); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", fmt.Sprintf("Added to %s.", collection.Name))

	return web.Back()
}

type Person struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Show(r *web.Request) *web.Response {
	collection, err := model.Query[models.Collection]().With("owner", "shares").Find(r, r.PathValue("collection"))
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewCollection(&collection)); err != nil {
		return web.Fail(err)
	}

	filters, err := actions.ReadMediaFilters(r)
	if err != nil {
		return web.Fail(err)
	}
	if collection.IsSmart() {
		// The saved filters decide what belongs; the page may still search, sort and narrow them.
		saved := actions.SmartFilters(collection.SmartFilters, filters.Viewer)
		saved.Sort, saved.Seed = filters.Sort, filters.Seed
		if filters.Q != "" {
			saved.Q = strings.TrimSpace(saved.Q + " " + filters.Q)
		}
		if filters.Rating > saved.Rating {
			saved.Rating = filters.Rating
		}
		filters = saved
	} else {
		filters.Collection = collection.ID
	}

	user := models.CurrentUser(r)
	can := func(ability auth.Ability[models.User]) bool {
		allowed, _ := auth.Can(r, ability)
		return allowed
	}

	people := []Person{}
	if collection.UserID == user.ID {
		people, err = db.Table("users").Select("id", "name").WhereNe("id", user.ID).OrderBy("name").Get[Person](r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Collections/Show", inertia.Props{
		"collection": collection,
		"filters":    filters,
		"can": map[string]bool{
			"contribute": can(models.ContributeToCollection(&collection)),
			"manage":     can(models.ManageCollection(&collection)),
			"own":        collection.UserID == user.ID,
		},
		"people": people,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return filters.Page(ctx, r.Page(48))
		}),
	})
}

type DetailsForm struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	CoverID     *int64 `json:"cover_id"`
}

func (f *DetailsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.CoverID, model.Exists[models.MediaItem]()),
	)
}

func Update(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageCollection(&collection)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[DetailsForm]()
	if err != nil {
		return web.Fail(err)
	}

	collection.Name = strings.TrimSpace(form.Name)
	collection.Description = nil
	if description := strings.TrimSpace(form.Description); description != "" {
		collection.Description = &description
	}
	if form.CoverID != nil {
		collection.CoverID = form.CoverID
	}
	if err := model.Save(r, &collection); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnCollection(&collection)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &collection); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", collection.Name+" was deleted. The photos and videos in it are untouched.")

	return web.RedirectRoute("collections.index")
}
