package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestFilesUploadInPiecesAndResume(t *testing.T) {
	client, root := newMediaClient(t)
	queue := queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	client.TravelTo(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	content := webtest.FakeImage("chunk", "x.png", 300, 200).Content
	half := int64(len(content) / 2)

	started := client.ActingAs(&member).PostJSON("/uploads/pending", map[string]any{
		"library_id": library.ID, "name": "IMG_0042.PNG", "size": len(content),
	}).AssertCreated().JSON[map[string]int64]()
	chunks := fmt.Sprintf("/uploads/pending/%d/chunks", started["id"])
	piece := func(offset int64, bytes []byte) *webtest.Response {
		return client.ActingAs(&member).Upload(chunks, url.Values{"offset": {strconv.FormatInt(offset, 10)}},
			webtest.File{Field: "chunk", Name: "blob", Content: bytes})
	}

	piece(0, content[:half]).AssertOK().AssertJSONPath("received", half)
	// A repeated piece, as after a dropped response, is refused with where to carry on.
	piece(0, content[:half]).AssertStatus(http.StatusConflict).AssertJSONPath("received", half)
	client.AssertDatabaseCount("media_items", 0)

	piece(half, content[half:]).AssertOK().AssertJSONPath("received", len(content))

	client.AssertDatabaseHas("media_items", db.Values{"library_id": library.ID, "path": "Uploads/2026-12/IMG_0042.png", "kind": "photo"})
	client.AssertDatabaseCount("pending_uploads", 0)
	if _, err := os.Stat(filepath.Join(library.Path, "Uploads", ".incoming", fmt.Sprintf("%d.part", started["id"]))); !os.IsNotExist(err) {
		t.Fatalf("the incoming piece file is still there: %v", err)
	}
	queue.AssertPushedTimes[jobs.ProcessMediaItem](1)
}

func TestPiecesOnlyGoToTheirOwnUpload(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	started := client.ActingAs(&owner).PostJSON("/uploads/pending", map[string]any{
		"library_id": library.ID, "name": "a.png", "size": 10,
	}).AssertCreated().JSON[map[string]int64]()
	chunks := fmt.Sprintf("/uploads/pending/%d/chunks", started["id"])

	client.ActingAs(&other).Upload(chunks, url.Values{"offset": {"0"}},
		webtest.File{Field: "chunk", Name: "blob", Content: []byte("0123456789")}).AssertNotFound()
	client.ActingAs(&owner).Upload(chunks, url.Values{"offset": {"0"}},
		webtest.File{Field: "chunk", Name: "blob", Content: []byte("0123456789ab")}).AssertInvalid("chunk")
	client.ActingAs(&owner).Upload(chunks, url.Values{"offset": {"0"}},
		webtest.File{Field: "chunk", Name: "blob", Content: []byte("0123456789")}).AssertInvalid("file")

	client.AssertDatabaseCount("media_items", 0)
}

func TestStaleUploadsAreForgotten(t *testing.T) {
	client, root := newMediaClient(t)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	started := client.ActingAs(&member).PostJSON("/uploads/pending", map[string]any{
		"library_id": library.ID, "name": "a.png", "size": 10,
	}).AssertCreated().JSON[map[string]int64]()
	part := filepath.Join(library.Path, "Uploads", ".incoming", fmt.Sprintf("%d.part", started["id"]))

	client.Travel(47 * time.Hour)
	if err := (jobs.ForgetStaleUploads{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("pending_uploads", 1)

	client.Travel(2 * time.Hour)
	if err := (jobs.ForgetStaleUploads{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("pending_uploads", 0)
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Fatalf("the stale piece file is still there: %v", err)
	}
}
