package feature_test

import (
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

func TestMembersUploadPhotosIntoAMonthlyFolder(t *testing.T) {
	client, root := newMediaClient(t)
	queue := queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryHomemade)
	client.TravelTo(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	fields := url.Values{"library_id": {strconv.FormatInt(library.ID, 10)}}

	client.ActingAs(&member).Get("/uploads/create").AssertOK().AssertInertia("Uploads/Create").
		AssertProp("libraries.0.name", library.Name)

	client.ActingAs(&member).Upload("/uploads", fields, webtest.FakeImage("file", "../IMG_0001.png", 64, 48)).AssertOK()
	client.ActingAs(&member).Upload("/uploads", fields, webtest.FakeImage("file", "IMG_0001.png", 64, 48)).AssertOK()

	folder := filepath.Join(library.Path, "Uploads", "2026-12")
	for _, name := range []string{"IMG_0001.png", "IMG_0001 (1).png"} {
		if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
			t.Fatalf("%s wasn't saved: %v", name, err)
		}
	}
	client.AssertDatabaseHas("media_items", db.Values{"library_id": library.ID, "path": "Uploads/2026-12/IMG_0001.png", "kind": "photo"})
	client.AssertDatabaseHas("media_items", db.Values{"library_id": library.ID, "path": "Uploads/2026-12/IMG_0001 (1).png"})
	queue.AssertPushedTimes[jobs.ProcessMediaItem](2)
}

func TestUploadsAcceptEveryPhoneFormat(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	client.TravelTo(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	fields := url.Values{"library_id": {strconv.FormatInt(library.ID, 10)}}
	ftyp := func(brand string) []byte {
		return append([]byte("\x00\x00\x00\x18ftyp"+brand+"\x00\x00\x00\x00"), []byte(brand+"isom")...)
	}

	client.ActingAs(&member).Upload("/uploads", fields, webtest.File{Field: "file", Name: "IMG_0002.HEIC", Content: ftyp("mif1")}).AssertOK()
	client.ActingAs(&member).Upload("/uploads", fields, webtest.File{Field: "file", Name: "clip.3gp", Content: ftyp("3gp4")}).AssertOK()

	client.AssertDatabaseHas("media_items", db.Values{"path": "Uploads/2026-12/IMG_0002.heif", "kind": "photo"})
	client.AssertDatabaseHas("media_items", db.Values{"path": "Uploads/2026-12/clip.3gp", "kind": "video"})
}

func TestUploadsMustBePhotosOrVideosForALibrary(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	client.ActingAs(&member).Upload("/uploads", url.Values{"library_id": {strconv.FormatInt(library.ID, 10)}},
		webtest.File{Field: "file", Name: "notes.jpg", Content: []byte("just some text, not a photo")}).
		AssertInvalid("file")
	client.ActingAs(&member).Upload("/uploads", url.Values{"library_id": {"999"}},
		webtest.FakeImage("file", "a.png", 8, 8)).
		AssertInvalid("library_id")
	client.ActingAs(&member).Upload("/uploads", url.Values{"library_id": {strconv.FormatInt(library.ID, 10)}}).
		AssertInvalid("file")

	client.AssertDatabaseCount("media_items", 0)
}

func TestGuestsCannotUpload(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	client.Upload("/uploads", url.Values{"library_id": {strconv.FormatInt(library.ID, 10)}},
		webtest.FakeImage("file", "a.png", 8, 8)).AssertRedirectToRoute("login")
	client.AssertDatabaseCount("media_items", 0)
}
