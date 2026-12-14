package redgifs

import (
	"path/filepath"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SettingsForm struct {
	LibraryID *int64 `json:"library_id"`
	Folder    string `json:"folder"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Folder, rule.Max(200)))
}

// Show is the Manage page for where RedGIFs saves land.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	libraries, err := model.Query[models.Library]().WhereEq("kind", models.LibraryGeneral).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Redgifs/Show", inertia.Props{"settings": settings, "libraries": libraries})
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.LibraryID != nil {
		library, err := model.Find[models.Library](r, *form.LibraryID)
		if err != nil || library.Kind != models.LibraryGeneral {
			return web.Invalid("library_id", "Choose a general library.")
		}
	}
	folder := filepath.Clean(filepath.FromSlash(strings.Trim(strings.TrimSpace(form.Folder), "/")))
	if folder == "." || folder == "" {
		folder = "RedGIFs"
	}
	if strings.HasPrefix(folder, "..") || filepath.IsAbs(folder) {
		return web.Invalid("folder", "Use a folder inside the library.")
	}

	settings, err := actions.LoadRedgifsSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	settings.LibraryID, settings.Folder = form.LibraryID, folder
	if settings.ID == 0 {
		err = model.Create(r, &settings)
	} else {
		err = model.Save(r, &settings)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Saved.")

	return web.Back()
}
