package collectionshares

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Share struct {
	UserID     int64                  `json:"user_id"`
	Permission models.SharePermission `json:"permission"`
}

func (f *Share) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.Permission, rule.Required, rule.In(models.ShareView, models.ShareContribute, models.ShareManage)),
	)
}

type Shares struct {
	Shares []Share `json:"shares"`
}

func (f *Shares) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Shares, rule.Max(100)))
}

// Update replaces who a collection is shared with, and how much each person may do.
func Update(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.OwnCollection(&collection)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Shares]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Table("collection_shares").WhereEq("collection_id", collection.ID).Delete(ctx); err != nil {
			return err
		}
		for _, share := range form.Shares {
			if share.UserID == collection.UserID {
				continue
			}
			_, err := db.Table("collection_shares").InsertOrIgnore(ctx, db.Values{
				"collection_id": collection.ID,
				"user_id":       share.UserID,
				"permission":    share.Permission,
				"created_at":    db.Raw("now()"),
				"updated_at":    db.Raw("now()"),
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
