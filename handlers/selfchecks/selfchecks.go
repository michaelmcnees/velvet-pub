package selfchecks

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CheckForm struct {
	CheckedOn string `json:"checked_on"`
	Note      string `json:"note"`
}

func (f *CheckForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CheckedOn, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Note, rule.Max(2000)),
	)
}

// Store notes that the person did a self-check. The browser sends its own date, so a late-night
// check lands on the right day.
func Store(r *web.Request) *web.Response {
	kind := r.PathValue("kind")
	if !slices.Contains(models.SelfCheckKinds, kind) {
		return web.Abort(404)
	}
	form, err := r.Validate[CheckForm]()
	if err != nil {
		return web.Fail(err)
	}
	check := models.SelfCheck{UserID: models.CurrentUser(r).ID, Kind: kind}
	check.CheckedOn, _ = time.Parse(time.DateOnly, form.CheckedOn)
	if note := strings.TrimSpace(form.Note); note != "" {
		check.Note = &note
	}
	if err := model.Create(r, &check); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Noted. Well done for checking.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	check, err := model.FromRoute[models.SelfCheck](r, "check")
	if err != nil {
		return web.Fail(err)
	}
	if check.UserID != models.CurrentUser(r).ID {
		return web.Fail(auth.DenyAsNotFound())
	}
	if err := model.Delete(r, &check); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
