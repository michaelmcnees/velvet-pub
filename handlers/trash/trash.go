package trash

import (
	"context"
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
		rule.Field(&f.MediaItemIDs, rule.Max(1000)),
	)
}

func Index(r *web.Request) *web.Response {
	canDelete, err := auth.Can(r, models.DeleteMediaForever())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Trash/Index", inertia.Props{
		"keepDays":  int(actions.TrashKeep.Hours() / 24),
		"canDelete": canDelete,
		"items": inertia.Scroll(func(ctx context.Context) (any, error) {
			return model.Query[models.MediaItem]().WhereNotNull("trashed_at").Latest("trashed_at").Latest("id").CursorPaginate(ctx, r.Page(48))
		}),
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Selection]()
	if err != nil {
		return web.Fail(err)
	}

	if len(form.MediaItemIDs) == 0 {
		return web.Invalid("media_item_ids", "Choose at least one photo or video.")
	}

	moved, err := actions.TrashItems(r, form.MediaItemIDs)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("Moved %s to the trash.", Plural(moved)))
	inertia.Flash(r, "trashed", form.MediaItemIDs)

	return web.Back()
}

func Plural(n int) string {
	if n == 1 {
		return "1 file"
	}

	return fmt.Sprintf("%d files", n)
}
