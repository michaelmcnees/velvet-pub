package feature_test

import (
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func processedPhoto(t *testing.T, kind models.LibraryKind) (*laraveltest.Client, int64) {
	t.Helper()
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, kind)
	writePhoto(t, filepath.Join(library.Path, "beach.jpg"), 90)

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if err := (jobs.ProcessMediaItem{MediaItemID: result.Pending[0]}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	return client, result.Pending[0]
}

func TestTheLibraryShowsProcessedItems(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryGeneral)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/library").AssertOK().AssertInertia("Home").
		AssertProp("hasLibraries", true).
		AssertProp("items.data.0.id", id)

	client.ActingAs(&user).Get("/library?show=videos").AssertPropMissing("items.data.0")
	client.ActingAs(&user).Get("/library?show=homemade").AssertPropMissing("items.data.0")
}

func TestHomemadeFilterShowsOnlyHomemadeLibraries(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryHomemade)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/library?show=homemade").AssertProp("items.data.0.id", id)
}

func TestSignedInPeopleCanViewFilesAndThumbnails(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryGeneral)
	user := client.Create(factories.User)
	base := "/media/" + strconv.FormatInt(id, 10)

	client.ActingAs(&user).Get(base).AssertOK().AssertInertia("Media/Show").AssertProp("title", "beach.jpg")
	client.ActingAs(&user).Get(base+"/file").AssertOK().AssertHeader("Content-Type", "image/jpeg")
	client.ActingAs(&user).Get(base+"/thumbnail").AssertOK().AssertHeader("Content-Type", "image/webp")
}

func TestGuestsCannotReachMedia(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryGeneral)
	base := "/media/" + strconv.FormatInt(id, 10)

	client.Get(base + "/file").AssertRedirectToRoute("login")
	client.Get(base + "/thumbnail").AssertRedirectToRoute("login")
}

func TestUnknownMediaIsNotFound(t *testing.T) {
	client, _ := newMediaClient(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/media/999999/file").AssertNotFound()
}
