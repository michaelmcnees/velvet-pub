package pendinguploads

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type NewPendingUpload struct {
	LibraryID int64  `json:"library_id"`
	Name      string `json:"name"`
	Size      int64  `json:"size"`
}

func (f *NewPendingUpload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LibraryID, rule.Required, model.Exists[models.Library]()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Size, rule.Required, rule.Min(1), rule.Max(actions.MaxUploadSize)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewPendingUpload]()
	if err != nil {
		return web.Fail(err)
	}

	library, err := model.Find[models.Library](r, form.LibraryID)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UploadTo(&library)); err != nil {
		return web.Fail(err)
	}

	upload := models.PendingUpload{UserID: models.CurrentUser(r).ID, LibraryID: library.ID, Name: form.Name, Size: form.Size}
	if err := actions.StartUpload(r, &library, &upload); err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]int64{"id": upload.ID, "chunk_size": actions.UploadChunkSize})
}
