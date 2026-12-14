package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
)

func TestHomeShelfStepsIntoFolders(t *testing.T) {
	c := newCatalogue(t)
	ctx := c.client.Context()
	processed := time.Now()
	for _, path := range []string{"Ana Rose/beach/1.jpg", "Ana Rose/beach/2.jpg", "Ana Rose/studio.jpg", "Bea/1.jpg"} {
		if err := model.Create(ctx, &models.MediaItem{LibraryID: c.library.ID, Path: path, Kind: models.MediaPhoto, Size: 1, ModifiedAt: processed, ProcessedAt: &processed}); err != nil {
			t.Fatal(err)
		}
	}

	// One library, so the top of the shelf is already its folders.
	c.get("/library").
		AssertProp("shelf.0.name", "Ana Rose").AssertProp("shelf.0.files", 3).
		AssertProp("shelf.1.folder", "Bea").AssertPropMissing("shelf.2")

	c.get("/library?library="+strconv.FormatInt(c.library.ID, 10)+"&folder=Ana+Rose").
		AssertProp("shelf.0.folder", "Ana Rose/beach").AssertProp("shelf.0.files", 2).AssertPropMissing("shelf.1").
		AssertPropMissing("items.data.3").AssertProp("items.data.2.path", "Ana Rose/beach/1.jpg")

	other := models.Library{Name: "Archive", Path: t.TempDir(), Kind: models.LibraryGeneral}
	if err := model.Create(ctx, &other); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.MediaItem{LibraryID: other.ID, Path: "old.jpg", Kind: models.MediaPhoto, Size: 1, ModifiedAt: processed, ProcessedAt: &processed}); err != nil {
		t.Fatal(err)
	}
	c.get("/library").AssertProp("shelf.0.name", "Archive").AssertProp("shelf.1.library", c.library.ID).AssertPropMissing("shelf.2")
}
