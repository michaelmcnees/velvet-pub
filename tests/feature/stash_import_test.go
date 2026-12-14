package feature_test

import (
	"database/sql"
	_ "embed"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	_ "modernc.org/sqlite"

	"app/models"
)

//go:embed testdata/stash_schema.sql
var stashSchema string

// writeStash builds a small Stash database: two studios, two tags, a performer with an alias and
// a link, a scene matched by OSHash, an image matched by path under /data, a zipped image, and a
// scene whose file Velvet doesn't have.
func writeStash(t *testing.T, version int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "stash-go.sqlite")

	stash, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer stash.Close()

	statements := stashSchema + `
		INSERT INTO schema_migrations VALUES (?, 0);
		INSERT INTO folders (id, basename, path) VALUES (1, 'videos', '/data/general/videos'), (2, 'photos', '/data/general/photos');
		INSERT INTO files (id, basename, parent_folder_id, zip_file_id) VALUES
			(1, 'renamed-in-stash.mp4', 1, NULL), (2, 'sunset.jpg', 2, NULL), (3, 'inside.jpg', 2, 9), (4, 'gone.mp4', 1, NULL);
		INSERT INTO files_fingerprints VALUES (1, 'oshash', 'a1b2c3d4e5f60718'), (1, 'md5', 'ffff');
		INSERT INTO studios (id, name, parent_id, details) VALUES (1, 'Moonlit', NULL, 'Indie studio'), (2, 'Moonlit After Dark', 1, NULL);
		INSERT INTO studio_urls VALUES (1, 0, 'https://moonlit.example');
		INSERT INTO tags (id, name, description) VALUES (1, 'Outdoors', 'Fresh air'), (2, 'Golden hour', NULL);
		INSERT INTO performers (id, name, disambiguation, gender, birthdate, country, favorite, details) VALUES
			(1, 'Ivy Rose', 'UK', 'FEMALE', '1995-04-12', 'GB', 1, 'Writes her own scripts');
		INSERT INTO performer_aliases VALUES (1, 'Ivy R');
		INSERT INTO performer_urls VALUES (1, 0, 'https://onlyfans.com/ivyrose');
		INSERT INTO scenes (id, title, details, date, rating, studio_id) VALUES
			(1, 'Evening swim', 'By the lake', '2024-06-01', 80, 2), (2, 'Lost scene', NULL, NULL, NULL, NULL);
		INSERT INTO scenes_files VALUES (1, 1, 1), (2, 4, 1);
		INSERT INTO scenes_tags VALUES (1, 1), (1, 2);
		INSERT INTO performers_scenes VALUES (1, 1);
		INSERT INTO images (id, title, rating, studio_id) VALUES (1, 'Sunset', 60, 1), (2, 'Zipped', NULL, NULL);
		INSERT INTO images_files VALUES (1, 2, 1), (2, 3, 1);
		INSERT INTO images_tags VALUES (1, 2);
		INSERT INTO performers_images VALUES (1, 1);`
	if _, err := stash.Exec(statements, version); err != nil {
		t.Fatal(err)
	}

	return path
}

func createItem(t *testing.T, client *laraveltest.Client, library models.Library, path string, kind models.MediaKind, oshash *string) models.MediaItem {
	t.Helper()
	item := models.MediaItem{LibraryID: library.ID, Path: path, Kind: kind, Size: 1, Oshash: oshash}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func TestStashImportCopiesTheCatalogueOntoMatchingFiles(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	hash := "a1b2c3d4e5f60718"
	video := createItem(t, client, library, "clips/swim.mp4", models.MediaVideo, &hash)
	photo := createItem(t, client, library, "photos/sunset.jpg", models.MediaPhoto, nil)

	client.CommandArgs([]string{"stash:import", "--map", "/data=" + root, writeStash(t, 85)}).
		AssertSuccessful().
		AssertOutputContains("Scenes and images matched").
		AssertErrorOutputContains("1 Stash files weren't found").
		AssertOutputContains("/data/general/videos/gone.mp4")

	ctx := client.Context()
	video, err := model.Query[models.MediaItem]().With("studio", "tags", "creators").Find(ctx, video.ID)
	if err != nil {
		t.Fatal(err)
	}
	if video.DisplayTitle() != "Evening swim" || *video.Details != "By the lake" || *video.Rating != 80 {
		t.Fatalf("scene details weren't copied: %+v", video)
	}
	if video.Date == nil || video.Date.Format("2006-01-02") != "2024-06-01" {
		t.Fatalf("scene date = %v", video.Date)
	}
	if video.Studio == nil || video.Studio.Name != "Moonlit After Dark" {
		t.Fatalf("scene studio = %+v", video.Studio)
	}
	if len(video.Tags) != 2 || len(video.Creators) != 1 || video.Creators[0].Name != "Ivy Rose" {
		t.Fatalf("scene tags %v, creators %v", video.Tags, video.Creators)
	}

	photo, err = model.Query[models.MediaItem]().With("tags", "creators").Find(ctx, photo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if photo.DisplayTitle() != "Sunset" || *photo.Rating != 60 || len(photo.Tags) != 1 || len(photo.Creators) != 1 {
		t.Fatalf("image wasn't matched by mapped path: %+v", photo)
	}

	client.AssertDatabaseHas("creators", db.Values{"name": "Ivy Rose", "disambiguation": "UK", "gender": "female", "country": "GB", "favorite": true})
	client.AssertDatabaseHas("creator_aliases", db.Values{"alias": "Ivy R"})
	client.AssertDatabaseHas("creator_links", db.Values{"url": "https://onlyfans.com/ivyrose"})
	client.AssertDatabaseHas("studios", db.Values{"name": "Moonlit", "url": "https://moonlit.example"})

	parent, err := model.Query[models.Studio]().WhereEq("name", "Moonlit").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("studios", db.Values{"name": "Moonlit After Dark", "parent_id": parent.ID})
}

func TestStashImportKeepsVelvetsOwnDetailsAndCanRunAgain(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	hash := "a1b2c3d4e5f60718"
	video := createItem(t, client, library, "clips/swim.mp4", models.MediaVideo, &hash)
	title := "Our title"
	if _, err := db.Table("media_items").WhereEq("id", video.ID).Update(client.Context(), db.Values{"title": title}); err != nil {
		t.Fatal(err)
	}
	stash := writeStash(t, 85)

	client.Command("stash:import " + stash).AssertSuccessful()
	client.Command("stash:import " + stash).AssertSuccessful()

	client.AssertDatabaseHas("media_items", db.Values{"id": video.ID, "title": "Our title", "rating": 80})
	client.AssertDatabaseCount("tags", 2)
	client.AssertDatabaseCount("creators", 1)
	client.AssertDatabaseCount("creator_aliases", 1)
	client.AssertDatabaseCount("media_item_tag", 2)
}

func TestStashImportRefusesOldOrForeignDatabases(t *testing.T) {
	client, _ := newMediaClient(t)

	client.Command("stash:import " + writeStash(t, 60)).
		AssertFailed().
		AssertErrorOutputContains("needs 73 or newer")

	notStash := filepath.Join(t.TempDir(), "notes.sqlite")
	if err := os.WriteFile(notStash, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	client.Command("stash:import " + notStash).
		AssertFailed().
		AssertErrorOutputContains("doesn't look like a Stash database")
}

func TestStashImportRejectsMalformedPathMappings(t *testing.T) {
	client, _ := newMediaClient(t)

	client.Command("stash:import --map /data " + writeStash(t, 85)).AssertExitCode(2)
}
