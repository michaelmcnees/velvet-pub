package whisparr

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Search struct {
	Q    string `json:"q"`
	Kind string `json:"kind"`
	Tag  string `json:"tag"`
}

// Settings is the page's view of the connection: the key itself never goes back to the browser.
type Settings struct {
	URL              string `json:"url"`
	HasKey           bool   `json:"has_key"`
	LibraryID        *int64 `json:"library_id"`
	RootFolder       string `json:"root_folder"`
	LibraryFolder    string `json:"library_folder"`
	QualityProfileID *int   `json:"quality_profile_id"`
	WebhookPath      string `json:"webhook_path"`
	HasStashDBKey    bool   `json:"has_stashdb_key"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	if search.Kind != "performer" && search.Kind != "studio" {
		search.Kind = "scene"
	}

	libraries, err := model.Query[models.Library]().WhereEq("kind", models.LibraryGeneral).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"libraries": libraries, "search": search}
	settings, err := actions.LoadWhisparr(r)
	switch {
	case errors.Is(err, actions.ErrWhisparrNotSet):
		props["settings"] = nil
		return inertia.Render("Whisparr/Show", props)
	case err != nil:
		return web.Fail(err)
	}

	props["settings"] = Settings{
		URL: settings.URL, HasKey: settings.APIKey.Value != "", LibraryID: settings.LibraryID,
		RootFolder: settings.RootFolder, LibraryFolder: settings.LibraryFolder,
		QualityProfileID: settings.QualityProfileID, WebhookPath: "/api/whisparr/" + settings.WebhookSecret,
		HasStashDBKey: settings.StashDBKey != nil && settings.StashDBKey.Value != "",
	}
	props["connection"] = inertia.Defer(func(ctx context.Context) (actions.WhisparrConnection, error) {
		return actions.CheckWhisparr(ctx, settings), nil
	})
	props["downloads"] = inertia.Defer(func(ctx context.Context) ([]actions.WhisparrDownload, error) {
		downloads, err := actions.WhisparrQueue(ctx, settings)
		if err != nil {
			return []actions.WhisparrDownload{}, nil
		}
		return downloads, nil
	})
	props["feeds"] = inertia.Defer(func(ctx context.Context) ([]actions.TagFeed, error) {
		feeds, err := actions.TagFeeds(ctx, settings)
		if err != nil {
			return []actions.TagFeed{}, nil
		}
		return feeds, nil
	})
	if term := strings.TrimSpace(search.Tag); term != "" && settings.StashDBKey != nil {
		props["tags"] = inertia.Defer(func(ctx context.Context) (map[string]any, error) {
			tags, err := actions.SearchStashTags(ctx, settings.StashDBKey.Value, term)
			if err != nil {
				return map[string]any{"items": []actions.StashTag{}, "error": "StashDB didn't answer: " + err.Error()}, nil
			}
			return map[string]any{"items": tags}, nil
		})
	}
	if term := strings.TrimSpace(search.Q); term != "" {
		props["results"] = inertia.Defer(func(ctx context.Context) (map[string]any, error) {
			results, err := actions.SearchWhisparr(ctx, settings, search.Kind, term)
			if err != nil {
				return map[string]any{"items": []actions.WhisparrResult{}, "error": "Whisparr's search didn't answer. Try again in a moment."}, nil
			}
			return map[string]any{"items": results}, nil
		})
	}

	return inertia.Render("Whisparr/Show", props)
}

type Connection struct {
	URL              string `json:"url"`
	APIKey           string `json:"api_key"`
	LibraryID        *int64 `json:"library_id"`
	RootFolder       string `json:"root_folder"`
	LibraryFolder    string `json:"library_folder"`
	QualityProfileID *int   `json:"quality_profile_id"`
	StashDBKey       string `json:"stashdb_key"`
}

func (f *Connection) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.URL, rule.Required, rule.Max(255), rule.URLSchemes("http", "https")),
		rule.Field(&f.APIKey, rule.Max(255)),
		rule.Field(&f.StashDBKey, rule.Max(2048)),
		rule.Field(&f.LibraryID, model.Exists[models.Library]()),
		rule.Field(&f.RootFolder, rule.Max(1024)),
		rule.Field(&f.LibraryFolder, rule.Max(1024)),
	)
}

// Update saves the connection. Leaving the key blank keeps the one already saved.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Connection]()
	if err != nil {
		return web.Fail(err)
	}

	if form.LibraryID != nil {
		library, err := model.Find[models.Library](r, *form.LibraryID)
		if err != nil {
			return web.Fail(err)
		}
		if library.Kind != models.LibraryGeneral {
			return web.Invalid("library_id", "Whisparr can only save into a general library.")
		}
	}
	folder := filepath.Clean("/" + filepath.FromSlash(strings.TrimSpace(form.LibraryFolder)))[1:]

	values := db.Values{
		"url": strings.TrimRight(strings.TrimSpace(form.URL), "/"), "library_id": form.LibraryID,
		"root_folder": strings.TrimRight(strings.TrimSpace(form.RootFolder), "/"), "library_folder": folder,
		"quality_profile_id": form.QualityProfileID,
	}

	settings, err := actions.LoadWhisparr(r)
	switch {
	case errors.Is(err, actions.ErrWhisparrNotSet):
		if strings.TrimSpace(form.APIKey) == "" {
			return web.Invalid("api_key", "Paste Whisparr's API key, from Settings › General.")
		}
		secret := make([]byte, 24)
		if _, err := rand.Read(secret); err != nil {
			return web.Fail(err)
		}
		settings = models.WhisparrSettings{
			URL: values["url"].(string), APIKey: crypt.Encrypted[string]{Value: strings.TrimSpace(form.APIKey)},
			LibraryID: form.LibraryID, RootFolder: values["root_folder"].(string), LibraryFolder: folder,
			QualityProfileID: form.QualityProfileID, WebhookSecret: hex.EncodeToString(secret),
		}
		if key := strings.TrimSpace(form.StashDBKey); key != "" {
			settings.StashDBKey = &crypt.Encrypted[string]{Value: key}
		}
		if err := model.Create(r, &settings); err != nil {
			return web.Fail(err)
		}
	case err != nil:
		return web.Fail(err)
	default:
		if key := strings.TrimSpace(form.APIKey); key != "" {
			values["api_key"] = key
		}
		if key := strings.TrimSpace(form.StashDBKey); key != "" {
			values["stash_db_key"] = key
		}
		if err := model.Update(r, &settings, values); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Whisparr settings saved.")

	return web.Back()
}
