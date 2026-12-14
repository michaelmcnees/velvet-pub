package restorations

import (
	"errors"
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

type Selection struct {
	MediaItemIDs []int64 `json:"media_item_ids"`
}

func (f *Selection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Max(1000), rule.Each(model.Exists[models.MediaItem]())),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}

	restored, err := actions.RestoreItems(r, form.MediaItemIDs)
	if errors.Is(err, actions.ErrRestoreTaken) {
		return web.Invalid("media_item_ids", err.Error()+". Move that file first, then restore again.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if restored == 1 {
		inertia.Flash(r, "status", "Restored 1 file.")
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Restored %d files.", restored))
	}

	return web.Back()
}
