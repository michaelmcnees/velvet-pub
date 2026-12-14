package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/models"
)

func TestVideoPhashFollowsStashsRecipe(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writeVideo(t, filepath.Join(library.Path, "clip.mp4"))
	item := models.MediaItem{Library: &library, LibraryID: library.ID, Path: "clip.mp4", Kind: models.MediaVideo, DurationMs: new(int64(3000))}

	first, err := actions.VideoPhash(client.Context(), &item)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := actions.VideoPhash(client.Context(), &item)
	if !regexp.MustCompile(`^[0-9a-f]{16}$`).MatchString(first) || first != again {
		t.Fatalf("phash = %q then %q", first, again)
	}
}

// identifySetup is a connected Whisparr with a StashDB key, a general video with fingerprints
// already worked out, and a homemade one.
func identifySetup(t *testing.T) (whisparrSetup, models.MediaItem, models.MediaItem) {
	t.Helper()
	w := connectWhisparr(t)
	w.client.WithoutRedirects().ActingAs(&w.admin).Put("/whisparr", url.Values{
		"url": {"http://whisparr.lan:6969"}, "library_id": {fmtInt(w.library.ID)}, "root_folder": {"/data/whisparr"},
		"library_folder": {"Scenes"}, "quality_profile_id": {"4"}, "stashdb_key": {"stash-key"},
	}).AssertFound()

	ctx := w.client.Context()
	processed := time.Now()
	general := models.MediaItem{LibraryID: w.library.ID, Path: "Scenes/a.mp4", Kind: models.MediaVideo, Size: 1, ModifiedAt: processed,
		ProcessedAt: &processed, Oshash: new("1234567890abcdef"), VideoPhash: new("fedcba0987654321"), Title: new("My own title")}
	if err := model.Create(ctx, &general); err != nil {
		t.Fatal(err)
	}
	homemade := createLibrary(t, w.client, t.TempDir(), models.LibraryHomemade)
	private := models.MediaItem{LibraryID: homemade.ID, Path: "us.mp4", Kind: models.MediaVideo, Size: 1, ModifiedAt: processed,
		ProcessedAt: &processed, Oshash: new("aaaaaaaaaaaaaaaa"), VideoPhash: new("bbbbbbbbbbbbbbbb")}
	if err := model.Create(ctx, &private); err != nil {
		t.Fatal(err)
	}

	return w, general, private
}

func TestIdentifyingFillsEmptyDetailsFromStashDB(t *testing.T) {
	w, general, private := identifySetup(t)
	fake := httpclienttest.New(w.client).
		Respond("stashdb.org/graphql", httpclienttest.JSON(map[string]any{"data": map[string]any{
			"findScenesBySceneFingerprints": [][]map[string]any{{{
				"id": "scene-1", "title": "Their title", "details": "A night swim.", "release_date": "2025-06-01",
				"studio":     map[string]any{"name": "Tall Frames"},
				"performers": []map[string]any{{"performer": map[string]any{"name": "Ana Rose"}}},
			}}},
		}})).
		PreventStrayRequests()

	if err := (jobs.IdentifyMedia{IDs: []int64{general.ID, private.ID}}).Handle(w.client.Context()); err != nil {
		t.Fatal(err)
	}

	fake.AssertSentCount(1)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		body := fmt.Sprint(req.Data())
		return req.Method == http.MethodPost && req.HasHeader("ApiKey", "stash-key") &&
			strings.Contains(body, "1234567890abcdef") && strings.Contains(body, "fedcba0987654321") &&
			!strings.Contains(body, "aaaaaaaaaaaaaaaa")
	})

	item, err := model.Query[models.MediaItem]().With("creators", "studio").Find(w.client.Context(), general.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *item.Title != "My own title" || item.Details == nil || *item.Details != "A night swim." || item.StashID == nil || *item.StashID != "scene-1" {
		t.Fatalf("item = %+v", item)
	}
	if item.Studio == nil || item.Studio.Name != "Tall Frames" || len(item.Creators) != 1 || item.Creators[0].Name != "Ana Rose" || item.IdentifiedAt == nil {
		t.Fatalf("studio = %+v creators = %+v", item.Studio, item.Creators)
	}
	untouched, _ := model.Find[models.MediaItem](w.client.Context(), private.ID)
	if untouched.IdentifiedAt != nil {
		t.Fatal("a homemade video was looked up")
	}
}

func TestIdentifyingWaitsForAKeyAndQueuesNewVideos(t *testing.T) {
	w, general, private := identifySetup(t)
	queued := queuetest.New(w.client)

	if err := (jobs.IdentifyNewMedia{}).Handle(w.client.Context()); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.IdentifyMedia]) bool {
		return len(job.Job.IDs) == 1 && job.Job.IDs[0] == general.ID
	})

	w.client.WithoutRedirects().ActingAs(&w.admin).Post(fmt.Sprintf("/media/%d/identification", general.ID), nil).AssertFound()
	queued.AssertPushedTimes[jobs.IdentifyMedia](2)
	w.client.WithoutRedirects().ActingAs(&w.admin).Post(fmt.Sprintf("/media/%d/identification", private.ID), nil).AssertNotFound()
}
