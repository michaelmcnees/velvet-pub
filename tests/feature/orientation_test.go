package feature_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/jobs"
	"app/models"
)

// writePhoneVideo writes a landscape-encoded clip that players turn upright, as phones record.
func writePhoneVideo(t *testing.T, path string) {
	t.Helper()
	flat := filepath.Join(t.TempDir(), "flat.mp4")
	writeVideo(t, flat)
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-display_rotation", "90", "-i", flat, "-c", "copy", path).CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v\n%s", err, out)
	}
}

func TestPhoneVideosCountAsVertical(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoneVideo(t, filepath.Join(library.Path, "phone.mp4"))

	result, err := actions.ScanLibrary(client.Context(), &library)
	if err != nil {
		t.Fatal(err)
	}
	if err := (jobs.ProcessMediaItem{MediaItemID: result.Pending[0]}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("media_items", db.Values{"id": result.Pending[0], "width": 120, "height": 160, "rotation": 90})
}

func TestOlderFilesGetTheirOrientationCorrected(t *testing.T) {
	client, root := newMediaClient(t)
	library := createLibrary(t, client, root, models.LibraryGeneral)
	writePhoneVideo(t, filepath.Join(library.Path, "phone.mp4"))
	processed, width, height := client.Now(), 160, 120
	item := models.MediaItem{LibraryID: library.ID, Path: "phone.mp4", Kind: models.MediaVideo, ProcessedAt: &processed, Width: &width, Height: &height}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	if err := (jobs.CorrectOrientation{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("media_items", db.Values{"id": item.ID, "width": 120, "height": 160, "rotation": 90})
}

func TestTheGridFiltersByShape(t *testing.T) {
	c := newCatalogue(t)
	for item, size := range map[int64][2]int{c.beach.ID: {600, 800}, c.studio.ID: {800, 600}, c.clip.ID: {500, 510}} {
		if _, err := db.Exec(c.client.Context(), "update media_items set width = ?, height = ? where id = ?", size[0], size[1], item); err != nil {
			t.Fatal(err)
		}
	}

	c.get("/library?shape=vertical").AssertProp("items.data.0.id", c.beach.ID).AssertPropMissing("items.data.1")
	c.get("/library?shape=horizontal").AssertProp("items.data.0.id", c.studio.ID).AssertPropMissing("items.data.1")
	c.get("/library?shape=square&show=videos").AssertProp("items.data.0.id", c.clip.ID).AssertPropMissing("items.data.1")
}
