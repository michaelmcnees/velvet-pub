package datenights

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

func visible(r *web.Request) *model.Builder[models.DateNight] {
	return model.Query[models.DateNight]().WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID)
}

func Index(r *web.Request) *web.Response {
	today := date.Now(r).Format(time.DateOnly)
	upcoming, err := visible(r).With("user").WhereRaw("planned_on >= ?", today).OrderBy("planned_on").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	past, err := visible(r).With("user").WhereRaw("planned_on < ?", today).Latest("planned_on").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("DateNights/Index", inertia.Props{"upcoming": upcoming, "past": past})
}

// options are what a plan can bring along: toys the planner can see, and ideas from the
// yes, no, maybe list that they and someone else both said yes or maybe to.
func options(r *web.Request) (inertia.Props, error) {
	me := models.CurrentUser(r).ID
	toys, err := model.Query[models.Toy]().WhereRaw("(not private or user_id = ?)", me).WhereEq("wishlist", false).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	wishes, err := db.Select[models.Wish](r, `select w.* from wishes w
		where exists (select 1 from wish_answers a where a.wish_id = w.id and a.user_id = ? and a.answer in ('yes', 'maybe'))
		and exists (select 1 from wish_answers a where a.wish_id = w.id and a.user_id <> ? and a.answer in ('yes', 'maybe'))
		order by w.category, w.id`, me, me)
	if err != nil {
		return nil, err
	}

	return inertia.Props{"toys": toys, "wishes": wishes}, nil
}

func Create(r *web.Request) *web.Response {
	props, err := options(r)
	if err != nil {
		return web.Fail(err)
	}
	props["night"] = nil

	return inertia.Render("DateNights/Edit", props)
}

type NightForm struct {
	PlannedOn string  `json:"planned_on"`
	Title     string  `json:"title"`
	Plan      string  `json:"plan"`
	Outfit    string  `json:"outfit"`
	Private   bool    `json:"private"`
	ToyIDs    []int64 `json:"toy_ids"`
	WishIDs   []int64 `json:"wish_ids"`
}

func (f *NightForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PlannedOn, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Plan, rule.Max(10000)),
		rule.Field(&f.Outfit, rule.Max(200)),
		rule.Field(&f.ToyIDs, rule.Max(24)),
		rule.Field(&f.WishIDs, rule.Max(24)),
	)
}

func save(r *web.Request, night *models.DateNight, form *NightForm, create bool) error {
	night.PlannedOn, _ = time.Parse(time.DateOnly, form.PlannedOn)
	night.Title = strings.TrimSpace(form.Title)
	night.Plan = strings.TrimSpace(form.Plan)
	night.Outfit = nil
	if outfit := strings.TrimSpace(form.Outfit); outfit != "" {
		night.Outfit = &outfit
	}
	night.Private = form.Private

	var err error
	if create {
		err = model.Create(r, night)
	} else {
		err = model.Save(r, night)
	}
	if err != nil {
		return err
	}

	allowed, err := options(r)
	if err != nil {
		return err
	}
	toyIDs := []int64{}
	for _, toy := range allowed["toys"].([]models.Toy) {
		if slices.Contains(form.ToyIDs, toy.ID) {
			toyIDs = append(toyIDs, toy.ID)
		}
	}
	wishIDs := []int64{}
	for _, wish := range allowed["wishes"].([]models.Wish) {
		if slices.Contains(form.WishIDs, wish.ID) {
			wishIDs = append(wishIDs, wish.ID)
		}
	}
	if _, err := model.Sync(r, night, "toys", toyIDs); err != nil {
		return err
	}
	_, err = model.Sync(r, night, "wishes", wishIDs)

	return err
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NightForm]()
	if err != nil {
		return web.Fail(err)
	}
	night := models.DateNight{UserID: models.CurrentUser(r).ID}
	if err := save(r, &night, &form, true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("datenights.show", "night", night.ID)
}

func find(r *web.Request) (models.DateNight, *web.Response) {
	night, err := model.FromRoute[models.DateNight](r, "night")
	if err != nil {
		return night, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewDateNight(&night)); err != nil {
		return night, web.Fail(err)
	}

	return night, nil
}

func Show(r *web.Request) *web.Response {
	night, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := model.Load(r, &night, "user", "toys", "wishes"); err != nil {
		return web.Fail(err)
	}
	viewer := models.CurrentUser(r).ID
	night.Toys = slices.DeleteFunc(night.Toys, func(toy models.Toy) bool { return toy.Private && toy.UserID != viewer })

	return inertia.Render("DateNights/Show", inertia.Props{"night": night, "mine": night.UserID == viewer})
}

func Edit(r *web.Request) *web.Response {
	night, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDateNight(&night)); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &night, "toys", "wishes"); err != nil {
		return web.Fail(err)
	}
	props, err := options(r)
	if err != nil {
		return web.Fail(err)
	}
	props["night"] = night

	return inertia.Render("DateNights/Edit", props)
}

func Update(r *web.Request) *web.Response {
	night, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDateNight(&night)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NightForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := save(r, &night, &form, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("datenights.show", "night", night.ID)
}

func Destroy(r *web.Request) *web.Response {
	night, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDateNight(&night)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &night); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("datenights.index")
}
