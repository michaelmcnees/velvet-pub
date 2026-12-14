package uploads

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
)

type NewUpload struct {
	LibraryID int64       `json:"library_id"`
	File      *web.Upload `json:"file"`
}

func (f *NewUpload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LibraryID, rule.Required, model.Exists[models.Library]()),
		rule.Field(&f.File, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	libraries, err := model.Query[models.Library]().WhereNull("parent_id").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Uploads/Create", inertia.Props{"libraries": libraries})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewUpload]()
	if err != nil {
		return web.Fail(err)
	}

	library, err := model.Find[models.Library](r, form.LibraryID)
	if err != nil {
		return web.Fail(err)
	}

	return Accept(r, &library, form.File)
}

// Accept saves one uploaded file into a library and queues it for processing.
func Accept(r *web.Request, library *models.Library, file *web.Upload) *web.Response {
	if err := auth.Authorize(r, models.UploadTo(library)); err != nil {
		return web.Fail(err)
	}

	id, err := actions.SaveUpload(r, library, file, date.Now(r))
	if errors.Is(err, actions.ErrUnsupportedUpload) {
		return web.Invalid("file", "Only photos and videos can be uploaded.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ProcessMediaItem{MediaItemID: id}); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]int64{"id": id})
}
