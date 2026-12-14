// Package librarylocations manages a library's extra folders. Each is kept as a child library
// so its files' paths stay relative to their own folder.
package librarylocations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
)

type NewLocation struct {
	Path string `json:"path"`
}

func (f *NewLocation) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Path, rule.Required, rule.Max(1024)))
}

// Store adds a folder to a library and scans it.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}
	if library.ParentID != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[NewLocation]()
	if err != nil {
		return web.Fail(err)
	}

	path, problem := actions.ResolveMediaFolder(services.From(r).Media.Root, form.Path)
	if problem != "" {
		return web.Invalid("path", problem)
	}
	if problem := actions.FolderOverlap(r, path); problem != "" {
		return web.Invalid("path", problem)
	}

	folder := models.Library{
		Name: library.Name, Path: path, Kind: library.Kind, FolderRule: library.FolderRule,
		OrganizerID: library.OrganizerID, ParentID: &library.ID,
	}
	if err := model.Create(r, &folder); err != nil {
		return web.Fail(err)
	}
	if err := jobs.QueueScan(r, &folder); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Added that folder to "+library.Name+". It's being scanned.")

	return web.RedirectRoute("libraries.index")
}

// Destroy takes a folder out of its library. Velvet forgets its files; they stay on disk.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}
	folder, err := model.Query[models.Library]().WhereEq("parent_id", library.ID).Find(r, r.PathValue("location"))
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &folder); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Removed that folder from "+library.Name+". Its files stay on disk.")

	return web.Back()
}
