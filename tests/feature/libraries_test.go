package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestAdminsCanAddALibraryInsideTheMediaRoot(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	admin := client.Create(factories.Admin)
	if err := os.Mkdir(filepath.Join(root, "Photos"), 0o755); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/libraries", url.Values{
		"name":        {"Photos"},
		"path":        {"Photos"},
		"kind":        {"general"},
		"folder_rule": {"none"},
	}).AssertRedirectToRoute("libraries.index")

	realRoot, _ := filepath.EvalSymlinks(root)
	client.AssertDatabaseHas("libraries", db.Values{"name": "Photos", "path": filepath.Join(realRoot, "Photos"), "kind": "general"})
	queued.AssertPushed[jobs.ScanLibrary]()
}

func TestLibrariesCannotPointOutsideTheMediaRoot(t *testing.T) {
	client, _ := newMediaClient(t)
	queuetest.New(client)
	admin := client.Create(factories.Admin)
	outside := t.TempDir()

	for _, path := range []string{outside, "../", "/etc", "does-not-exist"} {
		client.ActingAs(&admin).Post("/libraries", url.Values{
			"name": {"Sneaky"}, "path": {path}, "kind": {"general"}, "folder_rule": {"none"},
		}).AssertInvalid("path")
	}

	client.AssertDatabaseCount("libraries", 0)
}

func TestMembersCannotManageLibraries(t *testing.T) {
	client, root := newMediaClient(t)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)

	client.ActingAs(&member).Get("/libraries").AssertForbidden()
	client.ActingAs(&member).Post("/libraries", url.Values{"name": {"x"}, "path": {root}, "kind": {"general"}}).AssertForbidden()
	client.ActingAs(&member).Post("/libraries/"+strconv.FormatInt(library.ID, 10)+"/scans", url.Values{}).AssertForbidden()
	client.ActingAs(&member).Delete("/libraries/" + strconv.FormatInt(library.ID, 10)).AssertForbidden()
}

func TestAdminsCanRescanAndRemoveALibrary(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryHomemade)
	id := strconv.FormatInt(library.ID, 10)

	client.ActingAs(&admin).Get("/libraries").AssertOK().AssertInertia("Libraries/Index").AssertProp("libraries.0.name", library.Name)

	client.ActingAs(&admin).Post("/libraries/"+id+"/scans", url.Values{}).AssertRedirectToRoute("libraries.index")
	queued.AssertPushed(func(job queuetest.Job[jobs.ScanLibrary]) bool { return job.Job.LibraryID == library.ID })

	client.ActingAs(&admin).Delete("/libraries/" + id).AssertRedirectToRoute("libraries.index")
	client.AssertModelMissing(&library)
}
