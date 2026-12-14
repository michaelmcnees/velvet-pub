package listitems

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
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Max(500), rule.Each(model.Exists[models.MediaItem]())),
	)
}

func Store(r *web.Request) *web.Response {
	list, err := ownedList(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Additions]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddToList(r, list.ID, form.MediaItemIDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	list, err := ownedList(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("list_items").WhereEq("list_id", list.ID).WhereEq("media_item_id", r.PathValue("item")).Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func ownedList(r *web.Request) (models.List, error) {
	list, err := model.FromRoute[models.List](r, "list")
	if err != nil {
		return list, err
	}

	return list, auth.Authorize(r, models.OwnList(&list))
}
