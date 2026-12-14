package diarylocks

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Next struct {
	Next string `json:"next"`
}

// safeNext keeps the redirect after unlocking inside the diary.
func safeNext(next string) string {
	if strings.HasPrefix(next, "/together/diary") && !strings.HasPrefix(next, "//") {
		return next
	}

	return "/together/diary"
}

// Show asks for the diary PIN.
func Show(r *web.Request) *web.Response {
	query, err := r.Query[Next]()
	if err != nil {
		return web.Fail(err)
	}
	if !actions.DiaryLocked(r) {
		return web.Redirect(safeNext(query.Next))
	}

	return inertia.Render("Diary/Unlock", inertia.Props{"next": safeNext(query.Next)})
}

type Unlock struct {
	Pin  string `json:"pin"`
	Next string `json:"next"`
}

func (f *Unlock) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Pin, rule.Required, rule.Max(12)),
		rule.Field(&f.Next, rule.Max(500)),
	)
}

// Store checks the PIN. A few wrong guesses in a row pause the diary for a few minutes.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Unlock]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.DiaryPin == nil {
		return web.Redirect(safeNext(form.Next))
	}
	if err := actions.CheckDiaryPin(r, form.Pin); err != nil {
		return web.Invalid("pin", err.Error())
	}
	actions.UnlockDiary(r)

	return web.Redirect(safeNext(form.Next))
}

// Destroy locks the diary straight away.
func Destroy(r *web.Request) *web.Response {
	actions.LockDiary(r)

	return web.Redirect("/together")
}
