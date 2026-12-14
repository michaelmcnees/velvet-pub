package trashdeletions

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/trash"
	"app/models"
)

type Selection struct {
	MediaItemIDs []int64 `json:"media_item_ids"`
	// All empties the whole trash instead of a selection.
	All bool `json:"all"`
}

func (f *Selection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Max(1000)),
	)
}

// Store deletes files from the trash for good.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.DeleteMediaForever()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}

	ids := form.MediaItemIDs
	if form.All {
		trashed, err := model.Query[models.MediaItem]().WhereNotNull("trashed_at").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		ids = make([]int64, len(trashed))
		for i, item := range trashed {
			ids[i] = item.ID
		}
	}

	deleted, err := actions.DeleteForever(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Deleted %s for good.", trash.Plural(deleted)))

	return web.Back()
}
