package feature_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

type whisparrSetup struct {
	client   *laraveltest.Client
	admin    models.User
	library  models.Library
	settings models.WhisparrSettings
}

// connectWhisparr saves a connection whose root folder, /data/whisparr inside Whisparr's
// container, is the library's "Scenes" folder.
func connectWhisparr(t *testing.T) whisparrSetup {
	t.Helper()
	client, root := newMediaClient(t)
	admin := client.Create(factories.Admin)
	library := models.Library{Name: "Clips", Path: root, Kind: models.LibraryGeneral}
	if err := model.Create(client.Context(), &library); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().ActingAs(&admin).Put("/whisparr", url.Values{
		"url":                {"http://whisparr.lan:6969/"},
		"api_key":            {"secret-key"},
		"library_id":         {fmtInt(library.ID)},
		"root_folder":        {"/data/whisparr/"},
		"library_folder":     {"Scenes"},
		"quality_profile_id": {"4"},
	}).AssertFound()

	settings, err := actions.LoadWhisparr(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return whisparrSetup{client: client, admin: admin, library: library, settings: settings}
}

func fmtInt(id int64) string { return strconv.FormatInt(id, 10) }

func TestWhisparrConnectionKeepsItsKeySecret(t *testing.T) {
	w := connectWhisparr(t)

	if w.settings.APIKey.Value != "secret-key" || w.settings.URL != "http://whisparr.lan:6969" || w.settings.RootFolder != "/data/whisparr" {
		t.Fatalf("settings = %+v", w.settings)
	}
	stored, _ := db.Table("whisparr_settings").Value[string](w.client.Context(), "api_key")
	if strings.Contains(stored, "secret-key") {
		t.Fatal("api key stored in plain text")
	}

	httpclienttest.New(w.client).
		Respond("whisparr.lan:6969/api/v3/system/status", httpclienttest.JSON(map[string]string{"version": "3.3.1"})).
		Respond("whisparr.lan:6969/api/v3/rootfolder", httpclienttest.JSON([]map[string]any{{"id": 1, "path": "/data/whisparr"}})).
		Respond("whisparr.lan:6969/api/v3/qualityprofile", httpclienttest.JSON([]map[string]any{{"id": 4, "name": "Any"}}))
	page := w.client.ActingAs(&w.admin).Get("/whisparr").AssertOK().AssertInertia("Whisparr/Show")
	page.AssertProp("settings.has_key", true)
	if strings.Contains(page.Body, "secret-key") {
		t.Fatal("api key sent to the browser")
	}

	member := w.client.Create(factories.User)
	w.client.ActingAs(&member).Get("/whisparr").AssertForbidden()
}

func TestWhisparrNeverSavesIntoAHomemadeLibrary(t *testing.T) {
	w := connectWhisparr(t)
	ours := models.Library{Name: "Ours", Path: t.TempDir(), Kind: models.LibraryHomemade}
	if err := model.Create(w.client.Context(), &ours); err != nil {
		t.Fatal(err)
	}

	w.client.ActingAs(&w.admin).Put("/whisparr", url.Values{
		"url": {"http://whisparr.lan:6969"}, "library_id": {fmtInt(ours.ID)}, "root_folder": {"/data/whisparr"},
	}).AssertInvalid("library_id")
}

func TestWhisparrDownloadsArriveWithTheirDetails(t *testing.T) {
	w := connectWhisparr(t)
	queued := queuetest.New(w.client)
	scene := filepath.Join(w.library.Path, "Scenes", "Studio X", "Sunset Swim.mp4")
	if err := os.MkdirAll(filepath.Dir(scene), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scene, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}

	event := map[string]any{
		"eventType": "Download",
		"movie":     map[string]any{"id": 7, "filePath": "/data/whisparr/Studio X/Sunset Swim.mp4"},
		"movieFile": map[string]any{"path": "/data/whisparr/Studio X/Sunset Swim.mp4"},
	}
	w.client.PostJSON("/api/whisparr/wrong", event).AssertNotFound()
	queued.AssertNothingPushed()

	w.client.PostJSON("/api/whisparr/"+w.settings.WebhookSecret, event).AssertStatus(http.StatusNoContent)
	pushed := queued.Pushed[jobs.ImportWhisparrDownload]()
	if len(pushed) != 1 || pushed[0].Job.SceneID != 7 {
		t.Fatalf("pushed = %+v", pushed)
	}

	httpclienttest.New(w.client).
		Respond("whisparr.lan:6969/api/v3/movie/7", httpclienttest.JSON(map[string]any{
			"title": "Sunset Swim", "overview": "Golden hour.", "releaseDate": "2026-11-02T00:00:00Z", "studioTitle": "Studio X",
			"credits": []map[string]any{
				{"type": "cast", "performer": map[string]any{"name": "Ana Rose"}},
				{"type": "crew", "performer": map[string]any{"name": "Director"}},
			},
		})).
		PreventStrayRequests()
	if err := pushed[0].Job.Handle(w.client.Context()); err != nil {
		t.Fatal(err)
	}

	item, err := model.Query[models.MediaItem]().WhereEq("path", filepath.Join("Scenes", "Studio X", "Sunset Swim.mp4")).With("creators", "studio").First(w.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.Title == nil || *item.Title != "Sunset Swim" || item.Date == nil || item.Date.Format("2006-01-02") != "2026-11-02" {
		t.Fatalf("item = %+v", item)
	}
	if len(item.Creators) != 1 || item.Creators[0].Name != "Ana Rose" || item.Studio == nil || item.Studio.Name != "Studio X" {
		t.Fatalf("creators = %+v studio = %+v", item.Creators, item.Studio)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessMediaItem]) bool { return job.Job.MediaItemID == item.ID })
}

func TestWhisparrUpgradesReplaceTheOldCopy(t *testing.T) {
	w := connectWhisparr(t)
	queuetest.New(w.client)
	folder := filepath.Join(w.library.Path, "Scenes", "Studio X")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "Swim 1080p.mp4"), []byte("better"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := models.MediaItem{LibraryID: w.library.ID, Path: filepath.Join("Scenes", "Studio X", "Swim 480p.mp4"), Kind: models.MediaVideo, Rating: new(80)}
	if err := model.Create(w.client.Context(), &old); err != nil {
		t.Fatal(err)
	}

	id, err := actions.ImportWhisparrDownload(w.client.Context(), w.settings, "/data/whisparr/Studio X/Swim 1080p.mp4", 0,
		[]string{"/data/whisparr/Studio X/Swim 480p.mp4"})
	if err != nil {
		t.Fatal(err)
	}

	w.client.AssertDatabaseHas("media_items", db.Values{"id": id, "rating": 80, "trashed_at": nil})
	w.client.AssertDatabaseMissing("media_items", db.Values{"id": old.ID, "trashed_at": nil})
}

func TestWhisparrRenamesFollowTheFile(t *testing.T) {
	w := connectWhisparr(t)
	item := models.MediaItem{LibraryID: w.library.ID, Path: filepath.Join("Scenes", "old.mp4"), Kind: models.MediaVideo}
	if err := model.Create(w.client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	err := actions.RenameWhisparrFiles(w.client.Context(), w.settings, map[string]string{
		"/data/whisparr/old.mp4":    "/data/whisparr/Studio X/new.mp4",
		"/elsewhere/sneaky.mp4":     "/data/whisparr/x.mp4",
		"/data/whisparr/../etc.mp4": "/data/whisparr/y.mp4",
	})
	if err != nil {
		t.Fatal(err)
	}

	w.client.AssertDatabaseHas("media_items", db.Values{"id": item.ID, "path": filepath.Join("Scenes", "Studio X", "new.mp4")})
}

func TestScenesAndPerformersCanBeRequested(t *testing.T) {
	w := connectWhisparr(t)
	fake := httpclienttest.New(w.client).
		Respond("whisparr.lan:6969/api/v3/search/scene*", httpclienttest.JSON([]map[string]any{
			{"foreignId": "abc", "movie": map[string]any{"foreignId": "abc", "title": "Sunset Swim", "studioTitle": "Studio X"}},
		})).
		Respond("whisparr.lan:6969/api/v3/search/performer*", httpclienttest.JSON([]map[string]any{
			{"foreignId": "p1", "performer": map[string]any{"foreignId": "p1", "fullName": "Ana Rose"}},
		})).
		Respond("whisparr.lan:6969/api/v3/movie", httpclienttest.JSON(map[string]any{"id": 9})).
		Respond("whisparr.lan:6969/api/v3/performer", httpclienttest.JSON(map[string]any{"id": 3})).
		PreventStrayRequests()

	w.client.WithoutRedirects().ActingAs(&w.admin).Post("/whisparr/requests", url.Values{
		"kind": {"scene"}, "foreign_id": {"abc"}, "name": {"Sunset Swim"},
	}).AssertFound()
	w.client.WithoutRedirects().ActingAs(&w.admin).Post("/whisparr/requests", url.Values{
		"kind": {"performer"}, "foreign_id": {"p1"}, "name": {"Ana Rose"},
	}).AssertFound()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		return req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/api/v3/movie") &&
			req.HasHeader("X-Api-Key", "secret-key") && data["rootFolderPath"] == "/data/whisparr" &&
			data["qualityProfileId"] == float64(4) && data["monitored"] == true && data["foreignId"] == "abc"
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		return req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/api/v3/performer") &&
			data["searchOnAdd"] == true && data["fullName"] == "Ana Rose"
	})
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "/search/scene?term=stash%3Aabc")
	})
}

func TestStudiosCanBeWatched(t *testing.T) {
	w := connectWhisparr(t)
	fake := httpclienttest.New(w.client).
		Respond("whisparr.lan:6969/api/v3/search/studio*", httpclienttest.JSON([]map[string]any{
			{"foreignId": "s1", "studio": map[string]any{"foreignId": "s1", "title": "Tall Frames", "network": "Upright"}},
		})).
		Respond("whisparr.lan:6969/api/v3/studio", httpclienttest.JSON(map[string]any{"id": 5})).
		PreventStrayRequests()

	w.client.ActingAs(&w.admin).Get("/whisparr?q=Tall&kind=studio").
		AssertProp("search.kind", "studio")
	w.client.WithoutRedirects().ActingAs(&w.admin).Post("/whisparr/requests", url.Values{
		"kind": {"studio"}, "foreign_id": {"s1"}, "name": {"Tall Frames"},
	}).AssertFound()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		return req.Method == http.MethodPost && strings.HasSuffix(req.URL, "/api/v3/studio") &&
			data["monitored"] == true && data["searchOnAdd"] == true && data["rootFolderPath"] == "/data/whisparr" && data["title"] == "Tall Frames"
	})
}

func TestTagFeedsFollowAStashDBTagThroughWhisparr(t *testing.T) {
	w := connectWhisparr(t)
	w.client.WithoutRedirects().ActingAs(&w.admin).Put("/whisparr", url.Values{
		"url": {"http://whisparr.lan:6969"}, "library_id": {fmtInt(w.library.ID)}, "root_folder": {"/data/whisparr"},
		"library_folder": {"Scenes"}, "quality_profile_id": {"4"}, "stashdb_key": {"stash-key"},
	}).AssertFound()

	lists := []map[string]any{{"id": 2, "name": "Someone else's list", "implementation": "StashDBTagsImport"}}
	fake := httpclienttest.New(w.client).
		Respond("stashdb.org/graphql", httpclienttest.JSON(map[string]any{"data": map[string]any{"queryTags": map[string]any{
			"tags": []map[string]any{{"id": "t-vert", "name": "Vertical Video", "description": "Shot in portrait"}},
		}}})).
		Respond("whisparr.lan:6969/api/v3/importlist/schema", httpclienttest.JSON([]map[string]any{
			{"implementation": "TMDbImport", "fields": []map[string]any{}},
			{"implementation": "StashDBTagsImport", "configContract": "StashDBTagsSettings", "fields": []map[string]any{
				{"name": "apiKey", "value": ""}, {"name": "limit", "value": 100}, {"name": "tags", "value": ""}, {"name": "tagsFilter", "value": 0},
			}},
		})).
		Respond("whisparr.lan:6969/api/v3/importlist", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.Method == http.MethodPost {
				lists = append(lists, map[string]any{"id": 7, "name": req.Data()["name"], "implementation": "StashDBTagsImport"})
				return httpclienttest.JSON(map[string]any{"id": 7})
			}
			return httpclienttest.JSON(lists)
		})).
		Respond("whisparr.lan:6969/api/v3/importlist/7", httpclienttest.JSON(map[string]any{})).
		PreventStrayRequests()

	w.client.ActingAs(&w.admin).Get("/whisparr?tag=vertical").AssertProp("settings.has_stashdb_key", true)
	w.client.WithoutRedirects().ActingAs(&w.admin).Post("/whisparr/feeds", url.Values{"tag_id": {"t-vert"}, "tag_name": {"Vertical Video"}}).AssertFound()

	fake.AssertSent(func(req *httpclienttest.Request) bool {
		data := req.Data()
		if req.Method != http.MethodPost || !strings.HasSuffix(req.URL, "/api/v3/importlist") {
			return false
		}
		values := map[string]any{}
		for _, raw := range data["fields"].([]any) {
			field := raw.(map[string]any)
			values[field["name"].(string)] = field["value"]
		}
		return data["name"] == "Velvet · Vertical Video" && data["enableAuto"] == true && data["searchOnAdd"] == true &&
			data["rootFolderPath"] == "/data/whisparr" && values["apiKey"] == "stash-key" && values["tags"] == "t-vert" && values["limit"] == float64(50)
	})

	feeds, err := actions.TagFeeds(w.client.Context(), mustLoadWhisparr(t, w))
	if err != nil || len(feeds) != 1 || feeds[0].Name != "Vertical Video" {
		t.Fatalf("feeds = %+v, %v", feeds, err)
	}

	// Only Velvet's own feeds can be stopped from here.
	w.client.WithoutRedirects().ActingAs(&w.admin).Delete("/whisparr/feeds/2").AssertNotFound()
	w.client.WithoutRedirects().ActingAs(&w.admin).Delete("/whisparr/feeds/7").AssertFound()
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodDelete && strings.HasSuffix(req.URL, "/api/v3/importlist/7")
	})
}

func mustLoadWhisparr(t *testing.T, w whisparrSetup) models.WhisparrSettings {
	t.Helper()
	settings, err := actions.LoadWhisparr(w.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return settings
}

func TestWhisparrHistoryCatchesImportsTheWebhookMissed(t *testing.T) {
	w := connectWhisparr(t)
	queued := queuetest.New(w.client)
	ctx := w.client.Context()
	known := models.MediaItem{LibraryID: w.library.ID, Path: filepath.Join("Scenes", "Old.mp4"), Kind: models.MediaVideo, Size: 1, ModifiedAt: time.Now()}
	if err := model.Create(ctx, &known); err != nil {
		t.Fatal(err)
	}

	history := httpclienttest.New(w.client).
		Respond("whisparr.lan:6969/api/v3/history/since*", httpclienttest.JSON([]map[string]any{
			{"movieId": 8, "date": "2026-12-14T07:02:00Z", "data": map[string]string{"importedPath": "/data/whisparr/Studio X/Night Swim.mp4"}},
			{"movieId": 7, "date": "2026-12-14T07:01:00Z", "data": map[string]string{"importedPath": "/data/whisparr/Old.mp4"}},
			{"movieId": 9, "date": "2026-12-14T07:03:00Z", "data": map[string]string{"importedPath": "/elsewhere/Stray.mp4"}},
		}))

	if err := (jobs.SyncWhisparrImports{}).Handle(ctx); err != nil {
		t.Fatal(err)
	}

	history.AssertSent(func(req *httpclienttest.Request) bool {
		return strings.Contains(req.URL, "eventType=downloadFolderImported") && req.Header.Get("X-Api-Key") == "secret-key"
	})
	pushed := queued.Pushed[jobs.ImportWhisparrDownload]()
	if len(pushed) != 1 || pushed[0].Job.SceneID != 8 || pushed[0].Job.Path != "/data/whisparr/Studio X/Night Swim.mp4" {
		t.Fatalf("pushed = %+v", pushed)
	}
	settings, _ := actions.LoadWhisparr(ctx)
	if settings.ImportsCheckedAt == nil || !settings.ImportsCheckedAt.Equal(time.Date(2026, 12, 14, 7, 3, 0, 0, time.UTC)) {
		t.Fatalf("checked at = %v", settings.ImportsCheckedAt)
	}
}
