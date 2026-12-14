package roulette

import (
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Show lets someone pick what roulette plays, starting from their last choice.
func Show(r *web.Request) *web.Response {
	choice, err := Saved(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roulette/Show", inertia.Props{"choice": choice})
}

// Saved returns the signed-in person's last choice, or nil when they haven't spun yet.
func Saved(r *web.Request) (*models.RouletteChoice, error) {
	choice, err := model.Query[models.RouletteChoice]().WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &choice, nil
}

type Choice struct {
	Show   string `json:"show"`
	Length string `json:"length"`
	Shape  string `json:"shape"`
	Heat   string `json:"heat"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Show, rule.In("", "photos", "videos")),
		rule.Field(&f.Length, rule.In("", "short", "long")),
		rule.Field(&f.Shape, rule.In("", "vertical", "horizontal", "square")),
		rule.Field(&f.Heat, rule.In("", "covered", "bare", models.Clothed, models.Suggestive, models.Nude, models.Explicit)),
	)
}

// Store remembers the choice and spins with it.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Show == "photos" {
		form.Length = ""
	}

	_, err = db.Table("roulette_choices").Upsert(r, []db.Values{{
		"user_id": models.CurrentUser(r).ID, "show": form.Show, "length": form.Length, "shape": form.Shape, "heat": form.Heat,
		"created_at": date.Now(r), "updated_at": date.Now(r),
	}}, []string{"user_id"}, []string{"show", "length", "shape", "heat", "updated_at"})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("roulette.spin")
}
