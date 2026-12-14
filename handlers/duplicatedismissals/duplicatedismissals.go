package duplicatedismissals

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Dismissal struct {
	MediaItemIDs []int64 `json:"media_item_ids"`
}

func (f *Dismissal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Min(2), rule.Max(100), rule.Each(model.Exists[models.MediaItem]())),
	)
}

// Store marks a group as only looking alike, so it stops showing up as duplicates.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Dismissal]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DismissDuplicates(r, form.MediaItemIDs); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
