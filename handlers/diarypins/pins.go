package diarypins

import (
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Edit(r *web.Request) *web.Response {
	return inertia.Render("Diary/Pin", inertia.Props{"hasPin": models.CurrentUser(r).DiaryPin != nil})
}

type PinForm struct {
	CurrentPin string `json:"current_pin"`
	Pin        string `json:"pin"`
}

func (f *PinForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPin, rule.Max(12)),
		rule.Field(&f.Pin, rule.Required, rule.Regex(`^[0-9]{4,8}$`), rule.Confirmed),
	)
}

// Update sets or changes the person's diary PIN. Changing it needs the current one.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PinForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.DiaryPin != nil {
		if err := actions.CheckDiaryPin(r, form.CurrentPin); err != nil {
			return web.Invalid("current_pin", err.Error())
		}
	}
	hashed, err := hash.Make(r, form.Pin)
	if err != nil {
		return web.Fail(err)
	}
	user.DiaryPin = &hashed
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	actions.UnlockDiary(r)
	inertia.Flash(r, "status", "Diary PIN saved. The diary locks after 10 minutes away.")

	return web.Redirect("/together/diary")
}

type RemoveForm struct {
	CurrentPin string `json:"current_pin"`
	Password   string `json:"password"`
}

func (f *RemoveForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPin, rule.Max(12)),
		rule.Field(&f.Password, rule.Max(200)),
	)
}

// Destroy turns the diary lock off. Someone who forgot their PIN can use their account password.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[RemoveForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.DiaryPin == nil {
		return web.Redirect("/together/diary")
	}
	if form.Password != "" {
		if actions.DiaryGuessingPaused(r) {
			return web.Invalid("password", actions.ErrDiaryLockedOut.Error())
		}
		if !hash.Check(form.Password, user.Password) {
			_ = actions.RecordDiaryGuess(r)
			return web.Invalid("password", "That password isn't right.")
		}
	} else if err := actions.CheckDiaryPin(r, form.CurrentPin); err != nil {
		return web.Invalid("current_pin", err.Error())
	}
	user.DiaryPin = nil
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Diary lock turned off.")

	return web.Redirect("/together/diary")
}
