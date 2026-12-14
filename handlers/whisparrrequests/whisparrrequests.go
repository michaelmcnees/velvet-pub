package whisparrrequests

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Request struct {
	Kind      string `json:"kind"`
	ForeignID string `json:"foreign_id"`
	Name      string `json:"name"`
}

func (f *Request) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("scene", "performer", "studio")),
		rule.Field(&f.ForeignID, rule.Required, rule.Max(255)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

// Store asks Whisparr for a scene, or to watch a performer or studio for new scenes.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Request]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadWhisparr(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.RequestFromWhisparr(r, settings, form.Kind, form.ForeignID, form.Name)
	switch {
	case errors.Is(err, actions.ErrWhisparrIncomplete), errors.Is(err, actions.ErrWhisparrNotFound):
		inertia.Flash(r, "status", "Couldn't request that: "+err.Error()+".")
	case err != nil:
		inertia.Flash(r, "status", "Whisparr didn't accept that request. It may already be added.")
	case form.Kind == "studio":
		inertia.Flash(r, "status", "Whisparr is now watching "+form.Name+" for new scenes.")
	case form.Kind == "performer":
		inertia.Flash(r, "status", "Whisparr is now watching for "+form.Name+"'s scenes.")
	default:
		inertia.Flash(r, "status", "Requested "+form.Name+". It'll appear in Velvet when Whisparr finishes the download.")
	}

	return web.Back()
}
