package feature_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/models"
)

func TestScanningFindsPhotosAndVideosAndSkipsTheRest(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoto(t, filepath.Join(library.Path, "beach.jpg"), 10)
	writePhoto(t, filepath.Join(library.Path, "trip", "night.JPEG"), 20)
	writePhoto(t, filepath.Join(library.Path, ".hidden", "secret.jpg"), 30)
	writePhoto(t, filepath.Join(library.Path, "@eaDir", "thumb.jpg"), 40)
	if err := os.WriteFile(filepath.Join(library.Path, "notes.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(library.Path, "clip.mp4"), []byte("not really"), 0o644); err != nil {
		t.Fatal(err)
	}

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}

	if result.Added != 3 || len(result.Pending) != 3 {
		t.Fatalf("expected 3 new files, got %+v", result)
	}
	client.AssertDatabaseCount("media_items", 3)

	clip, err := model.Query[models.MediaItem]().WhereEq("path", "clip.mp4").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if clip.Kind != models.MediaVideo {
		t.Fatalf("expected clip.mp4 to be a video, got %s", clip.Kind)
	}
}

func TestRescanningPicksUpChangesAndMissingFiles(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	keep := filepath.Join(library.Path, "keep.jpg")
	change := filepath.Join(library.Path, "change.jpg")
	remove := filepath.Join(library.Path, "remove.jpg")
	writePhoto(t, keep, 1)
	writePhoto(t, change, 2)
	writePhoto(t, remove, 3)

	if _, err := actions.ScanLibrary(client.Context(), &library); err != nil {
		t.Fatal(err)
	}

	writePhoto(t, change, 200)
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(change, later, later); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(remove); err != nil {
		t.Fatal(err)
	}

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 0 || result.Changed != 1 || result.Missing != 1 || len(result.Pending) != 1 {
		t.Fatalf("expected one change and one missing file, got %+v", result)
	}

	gone, err := model.Query[models.MediaItem]().WhereEq("path", "remove.jpg").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if gone.MissingAt == nil {
		t.Fatal("expected remove.jpg to be marked missing")
	}

	writePhoto(t, remove, 3)
	result, err = actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if result.Added != 0 {
		t.Fatalf("a returning file should reuse its row, got %+v", result)
	}
}

func TestTheScanJobQueuesProcessingForNewFiles(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoto(t, filepath.Join(library.Path, "one.jpg"), 1)
	writePhoto(t, filepath.Join(library.Path, "two.jpg"), 2)

	if err := (jobs.ScanLibrary{LibraryID: library.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	queued.AssertPushedTimes[jobs.ProcessMediaItem](2)
}

func TestTheNightlyJobScansEveryLibrary(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	createLibrary(t, client, root, models.LibraryGeneral)
	createLibrary(t, client, root, models.LibraryHomemade)

	if err := (jobs.ScanAllLibraries{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	queued.AssertPushedTimes[jobs.ScanLibrary](2)
}
