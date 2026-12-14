package duplicateresolutions

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Resolution struct {
	Keep         int64   `json:"keep"`
	MediaItemIDs []int64 `json:"media_item_ids"`
}

func (f *Resolution) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Keep, rule.Required, model.Exists[models.MediaItem]()),
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Max(100), rule.Each(model.Exists[models.MediaItem]())),
	)
}

// Store keeps one copy, folds the others' tags, lists and details into it, and trashes the others.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Resolution]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.KeepDuplicate(r, form.Keep, form.MediaItemIDs); err != nil {
		return web.Fail(err)
	}

	trashed := len(form.MediaItemIDs) - 1
	if trashed == 1 {
		inertia.Flash(r, "status", "Kept one and moved 1 copy to the trash.")
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Kept one and moved %d copies to the trash.", trashed))
	}

	return web.Back()
}
