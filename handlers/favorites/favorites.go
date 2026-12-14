package favorites

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MediaItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("favorites").InsertOrIgnore(r, db.Values{"user_id": models.CurrentUser(r).ID, "media_item_id": item.ID})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MediaItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.Table("favorites").WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("media_item_id", item.ID).Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
