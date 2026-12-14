package collectionitems

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Additions struct {
	MediaItemIDs []int64 `json:"media_item_ids"`
}

func (f *Additions) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Max(1000), rule.Each(model.Exists[models.MediaItem]())),
	)
}

func Store(r *web.Request) *web.Response {
	collection, err := contributable(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Additions]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddToCollection(r, &collection, form.MediaItemIDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	collection, err := contributable(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("collection_items").
		WhereEq("collection_id", collection.ID).
		WhereEq("media_item_id", r.PathValue("item")).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func contributable(r *web.Request) (models.Collection, error) {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return collection, err
	}

	return collection, auth.Authorize(r, models.ContributeToCollection(&collection))
}
