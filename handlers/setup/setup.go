package setup

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type FirstAdmin struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *FirstAdmin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	if done, err := isDone(r); err != nil || done {
		return closed(err)
	}

	return inertia.Render("Setup/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if done, err := isDone(r); err != nil || done {
		return closed(err)
	}

	form, err := r.Validate[FirstAdmin]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: models.RoleAdmin, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func isDone(r *web.Request) (bool, error) {
	return model.Query[models.User]().Exists(r)
}

func closed(err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}

	return web.Abort(http.StatusNotFound)
}
