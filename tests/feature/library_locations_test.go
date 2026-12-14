package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestALibraryCanHoldSeveralFolders(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	if err := os.Mkdir(filepath.Join(root, "scenes"), 0o755); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post(fmt.Sprintf("/libraries/%d/locations", library.ID), url.Values{"path": {"scenes"}}).
		AssertRedirectToRoute("libraries.index")

	folder, err := model.Query[models.Library]().WhereEq("parent_id", library.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if folder.Name != library.Name || folder.Kind != library.Kind || filepath.Base(folder.Path) != "scenes" {
		t.Fatalf("folder = %+v", folder)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.ScanLibrary]) bool { return job.Job.LibraryID == folder.ID })

	client.ActingAs(&admin).Get("/libraries").
		AssertProp("libraries.0.id", library.ID).
		AssertProp("libraries.0.folders.0.id", folder.ID).
		AssertPropMissing("libraries.1")

	// Browsing the library includes what's in its extra folder.
	processed := time.Now()
	scene := models.MediaItem{LibraryID: folder.ID, Path: "Studio/Night.mp4", Kind: models.MediaVideo, Size: 1, ModifiedAt: processed, ProcessedAt: &processed}
	if err := model.Create(client.Context(), &scene); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Get(fmt.Sprintf("/library?library=%d", library.ID)).AssertProp("items.data.0.id", scene.ID)

	// Renaming the library renames its folders with it.
	client.ActingAs(&admin).Put(fmt.Sprintf("/libraries/%d", library.ID), url.Values{"name": {"Everything"}, "folder_rule": {"none"}})
	client.AssertDatabaseHas("libraries", map[string]any{"id": folder.ID, "name": "Everything"})

	client.ActingAs(&admin).Delete(fmt.Sprintf("/libraries/%d/locations/%d", folder.ID, library.ID)).AssertNotFound()
	client.ActingAs(&admin).Delete(fmt.Sprintf("/libraries/%d/locations/%d", library.ID, folder.ID))
	client.AssertDatabaseMissing("libraries", map[string]any{"id": folder.ID})
	client.AssertDatabaseHas("libraries", map[string]any{"id": library.ID})
}

func TestFoldersCannotOverlapAnotherLibrary(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	inside := filepath.Join(library.Path, "Nested")
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{library.Path, inside, "."} {
		client.ActingAs(&admin).Post(fmt.Sprintf("/libraries/%d/locations", library.ID), url.Values{"path": {path}}).AssertInvalid("path")
		client.ActingAs(&admin).Post("/libraries", url.Values{"name": {"Twice"}, "path": {path}, "kind": {"general"}, "folder_rule": {"none"}}).AssertInvalid("path")
	}
	client.AssertDatabaseCount("libraries", 1)
}
