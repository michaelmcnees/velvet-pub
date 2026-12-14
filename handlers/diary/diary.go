package diary

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Search struct {
	Whose string `json:"whose"`
	Page  int    `json:"page"`
}

// visible is every entry the signed-in person may read: their own and everything shared.
func visible(r *web.Request) *model.Builder[models.DiaryEntry] {
	return model.Query[models.DiaryEntry]().WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID)
}

func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}

	query := visible(r).With("user", "media").Latest("happened_on").Latest("id")
	switch search.Whose {
	case "mine":
		query = query.WhereEq("user_id", models.CurrentUser(r).ID)
	case "shared":
		query = query.WhereEq("private", false)
	default:
		search.Whose = ""
	}

	entries, err := query.SimplePaginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Diary/Index", inertia.Props{
		"entries": entries,
		"search":  search,
		"moods":   models.DiaryMoods,
		"hasPin":  models.CurrentUser(r).DiaryPin != nil,
	})
}

type Prefill struct {
	Media []int64 `json:"media"`
}

func Create(r *web.Request) *web.Response {
	prefill, err := r.Query[Prefill]()
	if err != nil {
		return web.Fail(err)
	}
	media := []models.MediaItem{}
	if len(prefill.Media) > 0 {
		media, err = model.Query[models.MediaItem]().WhereIn("id", prefill.Media[:min(len(prefill.Media), 24)]).WhereNull("trashed_at").Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	toys, err := toybox(r).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Diary/Edit", inertia.Props{"entry": nil, "media": media, "toys": toys, "moods": models.DiaryMoods})
}

type EntryForm struct {
	HappenedOn   string  `json:"happened_on"`
	Title        string  `json:"title"`
	Body         string  `json:"body"`
	Mood         string  `json:"mood"`
	Private      bool    `json:"private"`
	MediaItemIDs []int64 `json:"media_item_ids"`
	ToyIDs       []int64 `json:"toy_ids"`
}

func (f *EntryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HappenedOn, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.Title, rule.Max(200)),
		rule.Field(&f.Body, rule.Max(20000)),
		rule.Field(&f.Mood, rule.Max(20)),
		rule.Field(&f.MediaItemIDs, rule.Max(24), rule.Each(model.Exists[models.MediaItem]())),
		rule.Field(&f.ToyIDs, rule.Max(24)),
	)
}

func (f *EntryForm) fill(entry *models.DiaryEntry) {
	entry.HappenedOn, _ = time.Parse(time.DateOnly, f.HappenedOn)
	entry.Title = nil
	if title := strings.TrimSpace(f.Title); title != "" {
		entry.Title = &title
	}
	entry.Body = strings.TrimSpace(f.Body)
	entry.Mood = nil
	if slices.Contains(models.DiaryMoods, f.Mood) {
		entry.Mood = &f.Mood
	}
	entry.Private = f.Private
}

// link attaches the entry's media and the toys its author can see, and counts the day as a use.
func link(r *web.Request, entry *models.DiaryEntry, form *EntryForm) error {
	if _, err := model.Sync(r, entry, "media", form.MediaItemIDs); err != nil {
		return err
	}
	toyIDs := []int64{}
	if len(form.ToyIDs) > 0 {
		toys, err := toybox(r).WhereIn("id", form.ToyIDs).Get(r)
		if err != nil {
			return err
		}
		for _, toy := range toys {
			toyIDs = append(toyIDs, toy.ID)
		}
		if len(toyIDs) > 0 {
			_, err = db.Table("toys").WhereIn("id", toyIDs).
				WhereRaw("(last_used_on is null or last_used_on < ?)", entry.HappenedOn).
				Update(r, db.Values{"last_used_on": entry.HappenedOn})
			if err != nil {
				return err
			}
		}
	}
	_, err := model.Sync(r, entry, "toys", toyIDs)

	return err
}

// toybox is the owned toys the signed-in person can link to an entry.
func toybox(r *web.Request) *model.Builder[models.Toy] {
	return model.Query[models.Toy]().WhereRaw("(not private or user_id = ?)", models.CurrentUser(r).ID).WhereEq("wishlist", false)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}

	entry := models.DiaryEntry{UserID: models.CurrentUser(r).ID}
	form.fill(&entry)
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}
	if err := link(r, &entry, &form); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("diary.show", "entry", entry.ID)
}

func find(r *web.Request) (models.DiaryEntry, *web.Response) {
	entry, err := model.FromRoute[models.DiaryEntry](r, "entry")
	if err != nil {
		return entry, web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewDiaryEntry(&entry)); err != nil {
		return entry, web.Fail(err)
	}

	return entry, nil
}

func Show(r *web.Request) *web.Response {
	entry, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := model.Load(r, &entry, "user", "media", "toys"); err != nil {
		return web.Fail(err)
	}
	viewer := models.CurrentUser(r).ID
	entry.Toys = slices.DeleteFunc(entry.Toys, func(toy models.Toy) bool { return toy.Private && toy.UserID != viewer })

	return inertia.Render("Diary/Show", inertia.Props{
		"entry": entry,
		"mine":  entry.UserID == models.CurrentUser(r).ID,
	})
}

func Edit(r *web.Request) *web.Response {
	entry, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDiaryEntry(&entry)); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &entry, "media", "toys"); err != nil {
		return web.Fail(err)
	}
	toys, err := toybox(r).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Diary/Edit", inertia.Props{"entry": entry, "media": entry.Media, "toys": toys, "moods": models.DiaryMoods})
}

func Update(r *web.Request) *web.Response {
	entry, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDiaryEntry(&entry)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EntryForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.fill(&entry)
	if err := model.Save(r, &entry); err != nil {
		return web.Fail(err)
	}
	if err := link(r, &entry, &form); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("diary.show", "entry", entry.ID)
}

func Destroy(r *web.Request) *web.Response {
	entry, failed := find(r)
	if failed != nil {
		return failed
	}
	if err := auth.Authorize(r, models.WriteDiaryEntry(&entry)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Entry deleted.")

	return web.RedirectRoute("diary.index")
}
