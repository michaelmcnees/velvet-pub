package whisparrfeeds

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Feed struct {
	TagID   string `json:"tag_id"`
	TagName string `json:"tag_name"`
}

func (f *Feed) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TagID, rule.Required, rule.Max(64)),
		rule.Field(&f.TagName, rule.Required, rule.Max(255)),
	)
}

// Store has Whisparr follow a StashDB tag, grabbing new scenes that carry it.
func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Feed]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadWhisparr(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.FollowTag(r, settings, form.TagID, form.TagName)
	switch {
	case errors.Is(err, actions.ErrWhisparrIncomplete), errors.Is(err, actions.ErrNoStashDBKey), errors.Is(err, actions.ErrWhisparrNoTagList):
		inertia.Flash(r, "status", "Couldn't follow that tag: "+err.Error()+".")
	case err != nil:
		inertia.Flash(r, "status", "Whisparr didn't accept the tag feed. Check its StashDB key in Whisparr › Settings › Import Lists.")
	default:
		inertia.Flash(r, "status", "Whisparr will grab new "+form.TagName+" scenes, checking hourly.")
	}

	return web.Back()
}

// Destroy stops a tag feed. Scenes it already added stay in Whisparr.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	id, err := strconv.Atoi(r.PathValue("feed"))
	if err != nil {
		return web.Abort(404)
	}
	settings, err := actions.LoadWhisparr(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UnfollowTag(r, settings, id); errors.Is(err, actions.ErrWhisparrNotFound) {
		return web.Abort(404)
	} else if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Stopped that tag feed.")

	return web.Back()
}
