package feature_test

import (
	"errors"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestEveryPageReportsScanningAndProcessingProgress(t *testing.T) {
	client, root := newMediaClient(t)
	user := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	ctx := client.Context()
	now := client.Now()

	ready := createItem(t, client, library, "ready.jpg", models.MediaPhoto, nil)
	createItem(t, client, library, "waiting.jpg", models.MediaPhoto, nil)
	failed := createItem(t, client, library, "broken.jpg", models.MediaPhoto, nil)
	gone := createItem(t, client, library, "gone.jpg", models.MediaPhoto, nil)
	updates := map[int64]db.Values{
		ready.ID:  {"processed_at": now},
		failed.ID: {"failed_at": now},
		gone.ID:   {"missing_at": now},
	}
	for id, values := range updates {
		if _, err := db.Table("media_items").WhereEq("id", id).Update(ctx, values); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Table("libraries").WhereEq("id", library.ID).Update(ctx, db.Values{"scan_started_at": now}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/").AssertOK().
		AssertProp("activity.scanning", []string{library.Name}).
		AssertProp("activity.ready", 1).
		AssertProp("activity.waiting", 1).
		AssertProp("activity.failed", 1)

	client.Travel(4 * time.Hour)
	client.ActingAs(&user).Get("/").AssertOK().AssertProp("activity.scanning", []string{})
}

func TestGuestsGetNoActivity(t *testing.T) {
	client, _ := newMediaClient(t)

	client.Get("/login").AssertOK().AssertProp("activity", nil)
}

func TestScanningMarksTheLibraryUntilItFinishes(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoto(t, filepath.Join(library.Path, "a.jpg"), 10)

	if _, err := actions.ScanLibrary(client.Context(), &library); err != nil {
		t.Fatal(err)
	}

	scanned, err := model.Find[models.Library](client.Context(), library.ID)
	if err != nil {
		t.Fatal(err)
	}
	if scanned.ScanStartedAt != nil || scanned.ScannedAt == nil {
		t.Fatalf("scan_started_at = %v, scanned_at = %v", scanned.ScanStartedAt, scanned.ScannedAt)
	}
}

func TestProcessingThatKeepsFailingStopsCountingAsWaiting(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	item := createItem(t, client, library, "broken.jpg", models.MediaPhoto, nil)

	if err := (jobs.ProcessMediaItem{MediaItemID: item.ID}).Failed(client.Context(), errors.New("ffprobe failed")); err != nil {
		t.Fatal(err)
	}

	activity, err := actions.CurrentActivity(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if activity.Waiting != 0 || activity.Failed != 1 {
		t.Fatalf("activity = %+v", activity)
	}
}

func TestQueuedScansShowAsScanningRightAway(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	client.ActingAs(&admin).Post("/libraries/"+strconv.FormatInt(library.ID, 10)+"/scans", url.Values{}).
		AssertRedirectToRoute("libraries.index")

	client.ActingAs(&admin).Get("/libraries").AssertOK().AssertProp("activity.scanning", []string{library.Name})
}
