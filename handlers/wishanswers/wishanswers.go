package wishanswers

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Answer struct {
	WishID int64  `json:"wish_id"`
	Answer string `json:"answer"`
}

func (f *Answer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.WishID, rule.Required, model.Exists[models.Wish]()),
		rule.Field(&f.Answer, rule.In(models.WishYes, models.WishMaybe, models.WishNo, "")),
	)
}

// Store records or clears one answer.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Answer]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID

	if form.Answer == "" {
		_, err = db.Table("wish_answers").WhereEq("user_id", user).WhereEq("wish_id", form.WishID).Delete(r)
	} else {
		_, err = db.Table("wish_answers").Upsert(r, []db.Values{{
			"user_id": user, "wish_id": form.WishID, "answer": form.Answer,
			"created_at": db.Raw("now()"), "updated_at": db.Raw("now()"),
		}}, []string{"user_id", "wish_id"}, []string{"answer", "updated_at"})
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
