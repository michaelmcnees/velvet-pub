package users

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewUser struct {
	Name     string      `json:"name"`
	Email    string      `json:"email" transform:"lowercase"`
	Role     models.Role `json:"role"`
	Password string      `json:"password"`
}

func (f *NewUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleMember)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	people, err := model.Query[models.User]().OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Index", inertia.Props{"users": people})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageUsers()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewUser]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", form.Name+" can now sign in.")

	return web.RedirectRoute("users.index")
}

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", user.Name+" was removed.")

	return web.RedirectRoute("users.index")
}
