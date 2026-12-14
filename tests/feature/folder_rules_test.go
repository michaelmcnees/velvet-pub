package feature_test

import (
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestFoldersAreReadByTheLibrarysRule(t *testing.T) {
	cases := []struct {
		rule           models.FolderRule
		path           string
		creator, shoot string
	}{
		{models.FolderRuleNone, "Ana Rose/beach/1.jpg", "", ""},
		{models.FolderRuleCreator, "Ana Rose/beach/1.jpg", "Ana Rose", ""},
		{models.FolderRuleCreatorShoot, "ana_rose/beach/day 2/1.jpg", "ana rose", "ana rose · beach / day 2"},
		{models.FolderRuleCreatorShoot, "Ana.Rose/1.jpg", "Ana Rose", ""},
		{models.FolderRuleCreatorShoot, "loose.jpg", "", ""},
		{models.FolderRuleCreatorShoot, "Uploads/2026-12/1.jpg", "", ""},
	}

	for _, c := range cases {
		got := actions.ReadFolders(c.rule, c.path)
		if got.Creator != c.creator || got.Shoot != c.shoot {
			t.Errorf("%s %q: got %+v, want %q / %q", c.rule, c.path, got, c.creator, c.shoot)
		}
	}
}

func TestScansFileNewItemsByFolder(t *testing.T) {
	client, root := newMediaClient(t)
	queuetest.New(client)
	admin := client.Create(factories.Admin)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	library.FolderRule = models.FolderRuleCreatorShoot
	library.OrganizerID = &admin.ID
	if err := model.Save(client.Context(), &library); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"Ana Rose/Beach", "Bea"} {
		if err := os.MkdirAll(filepath.Join(library.Path, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writePhoto(t, filepath.Join(library.Path, "Ana Rose/Beach/1.jpg"), 1)
	writePhoto(t, filepath.Join(library.Path, "Ana Rose/Beach/2.jpg"), 2)
	writePhoto(t, filepath.Join(library.Path, "Bea/1.jpg"), 3)

	if err := (jobs.ScanLibrary{LibraryID: library.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("creators", 2)
	client.AssertDatabaseCount("creator_media_item", 3)
	client.AssertDatabaseHas("collections", db.Values{"name": "Ana Rose · Beach", "user_id": admin.ID})
	client.AssertDatabaseCount("collection_items", 2)

	// Filing again adds nothing new.
	if err := (jobs.ApplyFolderRule{LibraryID: library.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("creator_media_item", 3)
	client.AssertDatabaseCount("collections", 1)
}

func TestChangingTheFolderRuleFilesTheWholeLibrary(t *testing.T) {
	client, root := newMediaClient(t)
	queued := queuetest.New(client)
	admin := client.Create(factories.Admin)
	member := client.Create(factories.User)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	id := strconv.FormatInt(library.ID, 10)

	client.ActingAs(&member).Put("/libraries/"+id, url.Values{"name": {"x"}, "folder_rule": {"creator"}}).AssertForbidden()
	client.ActingAs(&admin).Put("/libraries/"+id, url.Values{"name": {"x"}, "folder_rule": {"sideways"}}).AssertInvalid("folder_rule")

	client.WithoutRedirects().ActingAs(&admin).Put("/libraries/"+id, url.Values{"name": {"Scenes"}, "folder_rule": {"creator_shoot"}}).AssertFound()
	client.AssertDatabaseHas("libraries", db.Values{"id": library.ID, "name": "Scenes", "folder_rule": "creator_shoot", "organizer_id": admin.ID})
	queued.AssertPushed(func(job queuetest.Job[jobs.ApplyFolderRule]) bool { return job.Job.LibraryID == library.ID })
}
