package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/jobs"
	"app/models"
)

func TestProcessingAPhotoMakesAThumbnailAndFingerprints(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoto(t, filepath.Join(library.Path, "beach.jpg"), 90)

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if err := (jobs.ProcessMediaItem{MediaItemID: result.Pending[0]}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	item, err := model.Find[models.MediaItem](client.Context(), result.Pending[0])
	if err != nil {
		t.Fatal(err)
	}
	if item.ProcessedAt == nil || item.Oshash == nil || item.Phash == nil || item.ThumbnailPath == nil {
		t.Fatalf("expected a processed photo, got %+v", item)
	}
	if *item.Width != 64 || *item.Height != 48 {
		t.Fatalf("expected 64x48, got %dx%d", *item.Width, *item.Height)
	}
	if item.DurationMs != nil {
		t.Fatal("photos have no duration")
	}
	if _, err := os.Stat(actions.CachePath(client.Context(), *item.ThumbnailPath)); err != nil {
		t.Fatalf("thumbnail not written: %v", err)
	}
}

func TestProcessingAVideoReadsItsLength(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writeVideo(t, filepath.Join(library.Path, "clip.mp4"))

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if err := (jobs.ProcessMediaItem{MediaItemID: result.Pending[0]}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	item, err := model.Find[models.MediaItem](client.Context(), result.Pending[0])
	if err != nil {
		t.Fatal(err)
	}
	if item.DurationMs == nil || *item.DurationMs < 2900 || *item.DurationMs > 3100 {
		t.Fatalf("expected about 3s, got %v", item.DurationMs)
	}
	if *item.Width != 160 || *item.Height != 120 {
		t.Fatalf("expected 160x120, got %dx%d", *item.Width, *item.Height)
	}
}

func TestIdenticalFilesShareAnOshash(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoto(t, filepath.Join(library.Path, "a.jpg"), 50)
	writePhoto(t, filepath.Join(library.Path, "copy", "a.jpg"), 50)

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range result.Pending {
		if err := (jobs.ProcessMediaItem{MediaItemID: id}).Handle(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	items, err := model.Query[models.MediaItem]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *items[0].Oshash != *items[1].Oshash || *items[0].Phash != *items[1].Phash {
		t.Fatal("expected duplicates to share their hashes")
	}
}
