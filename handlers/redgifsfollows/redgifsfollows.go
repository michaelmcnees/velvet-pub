package redgifsfollows

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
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

type NewFollow struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

func (f *NewFollow) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.FollowCreator, models.FollowTag, models.FollowNiche)),
		rule.Field(&f.Name, rule.Required, rule.Max(300)),
	)
}

type FollowChange struct {
	AutoSave bool `json:"auto_save"`
}

func (f *FollowChange) Rules() validation.Rules {
	return validation.For(f)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewFollow]()
	if err != nil {
		return web.Fail(err)
	}
	name, ok := actions.NormalizeRedgifsFollow(form.Kind, form.Name)
	if !ok {
		return web.Invalid("name", "Use a RedGIFs username, tag, niche, or a profile or niche link.")
	}

	user := models.CurrentUser(r).ID
	exists, err := db.Table("redgifs_follows").WhereEq("user_id", user).WhereEq("kind", form.Kind).WhereRaw("lower(name) = lower(?)", name).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.Invalid("name", "You already follow that.")
	}

	follow := models.RedgifsFollow{UserID: user, Kind: form.Kind, Name: name}
	if err := model.Create(r, &follow); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.CheckRedgifsFollow{FollowID: follow.ID}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Following "+name+". New posts appear in a moment.")

	return web.Back()
}

func owned(r *web.Request) (models.RedgifsFollow, error) {
	follow, err := model.FromRoute[models.RedgifsFollow](r, "follow")
	if err != nil {
		return follow, err
	}
	if follow.UserID != models.CurrentUser(r).ID {
		return follow, auth.DenyAsNotFound()
	}

	return follow, nil
}

func Update(r *web.Request) *web.Response {
	follow, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[FollowChange]()
	if err != nil {
		return web.Fail(err)
	}
	follow.AutoSave = form.AutoSave
	if err := model.Save(r, &follow); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	follow, err := owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &follow); err != nil {
		return web.Fail(err)
	}
	if err := actions.PruneRedgifsPosts(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
