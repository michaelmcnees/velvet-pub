package uploadchunks

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type NewChunk struct {
	Offset int64       `json:"offset"`
	Chunk  *web.Upload `json:"chunk"`
}

func (f *NewChunk) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Offset, rule.Min(0)),
		rule.Field(&f.Chunk, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	upload, err := model.FromRoute[models.PendingUpload](r, "upload")
	if err != nil {
		return web.Fail(err)
	}
	if upload.UserID != models.CurrentUser(r).ID {
		return web.Fail(auth.DenyAsNotFound())
	}
	form, err := r.Validate[NewChunk]()
	if err != nil {
		return web.Fail(err)
	}
	library, err := model.Find[models.Library](r, upload.LibraryID)
	if err != nil {
		return web.Fail(err)
	}

	received, id, err := actions.AppendUploadChunk(r, &library, &upload, form.Offset, form.Chunk, date.Now(r))
	switch {
	case errors.Is(err, actions.ErrUploadOffset):
		return web.JSON(map[string]int64{"received": received}).WithStatus(http.StatusConflict)
	case errors.Is(err, actions.ErrUploadTooLarge):
		return web.Invalid("chunk", "This piece runs past the end of the file.")
	case errors.Is(err, actions.ErrUnsupportedUpload):
		return web.Invalid("file", "Only photos and videos can be uploaded.")
	case err != nil:
		return web.Fail(err)
	}
	if id == 0 {
		return web.JSON(map[string]int64{"received": received})
	}

	if _, err := queue.Dispatch(r, jobs.ProcessMediaItem{MediaItemID: id}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int64{"received": received, "id": id})
}
