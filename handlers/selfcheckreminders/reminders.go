package selfcheckreminders

import (
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

type ReminderForm struct {
	Remind bool `json:"remind"`
}

func (f *ReminderForm) Rules() validation.Rules {
	return validation.For(f)
}

// Update turns the monthly nudge for one kind of self-check on or off.
func Update(r *web.Request) *web.Response {
	kind := r.PathValue("kind")
	if !slices.Contains(models.SelfCheckKinds, kind) {
		return web.Abort(404)
	}
	form, err := r.Validate[ReminderForm]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r).ID
	if _, err := db.Table("self_check_reminders").WhereEq("user_id", me).WhereEq("kind", kind).Delete(r); err != nil {
		return web.Fail(err)
	}
	if form.Remind {
		if err := model.Create(r, &models.SelfCheckReminder{UserID: me, Kind: kind}); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
