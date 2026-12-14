package toys

import (
	"slices"
	"strings"

	"go.laravel.com/auth"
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

// Visible is every toy the signed-in person may see: their own and everything shared.
func Visible(r *web.Request) *model.Builder[models.Toy] {
	return model.Query[models.Toy]().WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID)
}

type Search struct {
	Wishlist bool `json:"wishlist"`
}

func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	toys, err := Visible(r).With("user").WhereEq("wishlist", search.Wishlist).
		OrderByRaw("last_used_on desc nulls last").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Toys/Index", inertia.Props{"toys": toys, "search": search})
}

func options() inertia.Props {
	return inertia.Props{"kinds": models.ToyKinds, "materials": models.ToyMaterials}
}

func Create(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	props := options()
	props["toy"] = nil
	props["wishlist"] = search.Wishlist

	return inertia.Render("Toys/Edit", props)
}

type ToyForm struct {
	Name      string      `json:"name"`
	Kind      string      `json:"kind"`
	Brand     string      `json:"brand"`
	Material  string      `json:"material"`
	CareNotes string      `json:"care_notes"`
	URL       string      `json:"url"`
	Wishlist  bool        `json:"wishlist"`
	Private   bool        `json:"private"`
	Photo     *web.Upload `json:"photo"`
	// PhotoURL is a shop's product photo, fetched when no photo is uploaded.
	PhotoURL string `json:"photo_url"`
}

func (f *ToyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(200)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.ToyKinds...)),
		rule.Field(&f.Brand, rule.Max(200)),
		rule.Field(&f.CareNotes, rule.Max(5000)),
		rule.Field(&f.URL, rule.URL, rule.Max(2048)),
		rule.Field(&f.Photo, rule.Image),
		rule.Field(&f.PhotoURL, rule.URL, rule.Max(2048)),
	)
}

func optional(value string) *string {
	if value = strings.TrimSpace(value); value == "" {
		return nil
	}

	return &value
}

func (f *ToyForm) fill(toy *models.Toy) {
	toy.Name = strings.TrimSpace(f.Name)
	toy.Kind = f.Kind
	toy.Brand = optional(f.Brand)
	toy.Material = nil
	if slices.Contains(models.ToyMaterials, f.Material) {
		toy.Material = &f.Material
	}
	toy.CareNotes = strings.TrimSpace(f.CareNotes)
	toy.URL = optional(f.URL)
	toy.Wishlist = f.Wishlist
	toy.Private = f.Private
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ToyForm]()
	if err != nil {
		return web.Fail(err)
	}

	toy := models.Toy{UserID: models.CurrentUser(r).ID}
	form.fill(&toy)
	if err := model.Create(r, &toy); err != nil {
		return web.Fail(err)
	}
	if failed := savePhoto(r, &toy, &form); failed != nil {
		return failed
	}
	if failed := checkPrice(r, &toy); failed != nil {
		return failed
	}

	return web.RedirectRoute("toys.show", "toy", toy.ID)
}

// checkPrice gets a first price for a wishlist item straight away, rather than waiting for the daily check.
func checkPrice(r *web.Request, toy *models.Toy) *web.Response {
	if !toy.Wishlist || toy.URL == nil {
		return nil
	}
	if _, err := queue.Dispatch(r, jobs.CheckToyPrice{ToyID: toy.ID}); err != nil {
		return web.Fail(err)
	}

	return nil
}

func savePhoto(r *web.Request, toy *models.Toy, form *ToyForm) *web.Response {
	switch {
	case form.Photo != nil:
		if err := actions.SaveToyPhoto(r, toy, form.Photo); err != nil {
			return web.Fail(err)
		}
	case form.PhotoURL != "":
		// A shop that won't hand over its photo shouldn't stop the toy being saved.
		if err := actions.SaveToyPhotoFrom(r, toy, form.PhotoURL); err != nil {
			inertia.Flash(r, "status", "Saved, but the shop's photo couldn't be fetched. Add one yourself.")
		}
	}

	return nil
}

func find(r *web.Request) (models.Toy, *web.Response) {
	toy, err := model.FromRoute[models.Toy](r, "toy")
	if err != nil {
		return toy, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewToy(&toy)); err != nil {
		return toy, web.Fail(err)
	}

	return toy, nil
}

func Show(r *web.Request) *web.Response {
	toy, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := model.Load(r, &toy, "user"); err != nil {
		return web.Fail(err)
	}
	entries, err := model.Query[models.DiaryEntry]().
		WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID).
		WhereRaw("exists (select 1 from diary_entry_toy dt where dt.diary_entry_id = diary_entries.id and dt.toy_id = ?)", toy.ID).
		With("user").Latest("happened_on").Limit(5).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if actions.DiaryLocked(r) {
		entries = []models.DiaryEntry{}
	}

	return inertia.Render("Toys/Show", inertia.Props{
		"toy":     toy,
		"entries": entries,
		"mine":    toy.UserID == models.CurrentUser(r).ID,
	})
}

func Edit(r *web.Request) *web.Response {
	toy, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteToy(&toy)); err != nil {
		return web.Fail(err)
	}
	props := options()
	props["toy"] = toy
	props["wishlist"] = toy.Wishlist

	return inertia.Render("Toys/Edit", props)
}

func Update(r *web.Request) *web.Response {
	toy, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteToy(&toy)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ToyForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&toy)
	if err := model.Save(r, &toy); err != nil {
		return web.Fail(err)
	}
	if failed := savePhoto(r, &toy, &form); failed != nil {
		return failed
	}
	if failed := checkPrice(r, &toy); failed != nil {
		return failed
	}

	return web.RedirectRoute("toys.show", "toy", toy.ID)
}

func Destroy(r *web.Request) *web.Response {
	toy, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteToy(&toy)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &toy); err != nil {
		return web.Fail(err)
	}
	actions.DeleteToyPhoto(r, &toy)
	inertia.Flash(r, "status", "Removed from the toy box.")

	return web.RedirectRoute("toys.index")
}
