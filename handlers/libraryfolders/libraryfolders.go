package libraryfolders

import (
	"net/url"
	"path/filepath"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type NewFolder struct {
	In   string `json:"in"`
	Name string `json:"name"`
}

func (f *NewFolder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.In, rule.Max(1024)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewFolder]()
	if err != nil {
		return web.Fail(err)
	}

	root := services.From(r).Media.Root
	path, problem := actions.CreateMediaFolder(root, form.In, form.Name)
	if problem != "" {
		return web.Invalid("name", problem)
	}

	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return web.Fail(err)
	}
	relative, err := filepath.Rel(realRoot, path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/libraries/create?in=" + url.QueryEscape(filepath.ToSlash(relative)))
}
