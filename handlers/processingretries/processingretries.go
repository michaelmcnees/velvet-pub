package processingretries

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

// A Retry names failed files to try again, or asks for every failed file or every lost one.
type Retry struct {
	MediaItemIDs []int64 `json:"media_item_ids"`
	Which        string  `json:"which"`
}

func (f *Retry) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Max(1000)),
		rule.Field(&f.Which, rule.In("", "selected", "failed", "lost")),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Retry]()
	if err != nil {
		return web.Fail(err)
	}

	var ids []int64
	switch form.Which {
	case "lost":
		ids, err = actions.LostItems(r)
	case "failed":
		var failed []int64
		if failed, err = db.Select[int64](r, "select id from media_items where failed_at is not null and processed_at is null and missing_at is null and trashed_at is null"); err == nil {
			ids, err = actions.ResetFailedItems(r, failed)
		}
	default:
		if len(form.MediaItemIDs) == 0 {
			return web.Invalid("media_item_ids", "Choose at least one file.")
		}
		ids, err = actions.ResetFailedItems(r, form.MediaItemIDs)
	}
	if err != nil {
		return web.Fail(err)
	}
	if err := jobs.QueueProcessing(r, ids); err != nil {
		return web.Fail(err)
	}

	if len(ids) == 1 {
		inertia.Flash(r, "status", "Trying 1 file again.")
	} else {
		inertia.Flash(r, "status", fmt.Sprintf("Trying %d files again.", len(ids)))
	}

	return web.Back()
}
