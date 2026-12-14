// Package uploadshortcuts sets up the iPhone Shortcut that sends photos and videos to Velvet.
package uploadshortcuts

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	libraries, err := model.Query[models.Library]().WhereNull("parent_id").OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := model.Query[models.APIToken]().WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("scope", models.TokenScopeUploads).Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Uploads/Shortcut", inertia.Props{"libraries": libraries, "keys": keys})
}

type NewKey struct {
	Name string `json:"name"`
}

func (f *NewKey) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewKey]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := apitokens.Issue(r, models.CurrentUser(r).ID, form.Name, models.TokenScopeUploads); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("uploads.shortcut")
}
