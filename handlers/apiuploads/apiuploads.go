// Package apiuploads takes files sent with an upload key, such as from the iPhone Shortcut.
package apiuploads

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/uploads"
	"app/models"
)

type NewUpload struct {
	File *web.Upload `json:"file"`
}

func (f *NewUpload) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required))
}

func Store(r *web.Request) *web.Response {
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewUpload]()
	if err != nil {
		return web.Fail(err)
	}

	return uploads.Accept(r, &library, form.File)
}
