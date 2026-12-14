package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func TestAdminsBrowseFoldersWhenAddingALibrary(t *testing.T) {
	client, root := newMediaClient(t)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	for _, folder := range []string{"Photos/Trips", "Videos", ".hidden", "@eaDir"} {
		if err := os.MkdirAll(filepath.Join(root, folder), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writePhoto(t, filepath.Join(root, "loose.jpg"), 10)

	client.ActingAs(&admin).Get("/libraries/create").AssertOK().AssertInertia("Libraries/Create").
		AssertProp("browse.path", "").
		AssertProp("browse.parent", nil).
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("browse.folders", 3).Etc() }).
		AssertProp("browse.folders.0.name", "Photos").
		AssertProp("browse.folders.1.name", "Videos").
		AssertProp("browse.folders.2.name", "general").
		AssertProp("browse.folders.2.library", library.Name).
		AssertProp("browse.folders.0.library", nil)

	client.ActingAs(&admin).Get("/libraries/create?in=Photos").AssertOK().
		AssertProp("browse.path", "Photos").
		AssertProp("browse.parent", "").
		AssertProp("browse.folders.0.path", "Photos/Trips")

	for _, outside := range []string{"../", "/etc", "missing"} {
		client.ActingAs(&admin).Get("/libraries/create?in="+url.QueryEscape(outside)).AssertOK().
			AssertProp("browse.path", "")
	}
}

func TestAdminsCreateFoldersInsideTheMediaRoot(t *testing.T) {
	client, root := newMediaClient(t)
	admin := client.Create(factories.Admin)
	if err := os.Mkdir(filepath.Join(root, "Photos"), 0o755); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Post("/libraries/folders", url.Values{"in": {"Photos"}, "name": {"Beach days"}}).
		AssertRedirect("/libraries/create?in=Photos%2FBeach+days")
	if info, err := os.Stat(filepath.Join(root, "Photos", "Beach days")); err != nil || !info.IsDir() {
		t.Fatalf("folder wasn't created: %v", err)
	}

	for _, name := range []string{"../escape", ".secret", "Beach days", ""} {
		client.ActingAs(&admin).Post("/libraries/folders", url.Values{"in": {"Photos"}, "name": {name}}).AssertInvalid("name")
	}
	client.ActingAs(&admin).Post("/libraries/folders", url.Values{"in": {"../"}, "name": {"Out"}}).AssertInvalid("name")
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "Out")); err == nil {
		t.Fatal("created a folder outside the media root")
	}
}

func TestMembersCannotCreateFolders(t *testing.T) {
	client, root := newMediaClient(t)
	member := client.Create(factories.User)

	client.ActingAs(&member).Post("/libraries/folders", url.Values{"name": {"Mine"}}).AssertForbidden()
	if _, err := os.Stat(filepath.Join(root, "Mine")); err == nil {
		t.Fatal("member created a folder")
	}
}
