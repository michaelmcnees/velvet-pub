package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type catalogue struct {
	client  *laraveltest.Client
	user    models.User
	library models.Library
	beach   models.MediaItem
	studio  models.MediaItem
	clip    models.MediaItem
	ana     models.Creator
	velour  models.Studio
	sunset  models.Tag
}

// newCatalogue seeds three processed items: a rated beach photo by Ana tagged "sunset", a photo from
// the Velour studio, and a long video. A fourth item still waiting on thumbnails stays hidden.
func newCatalogue(t *testing.T, with ...laraveltest.Option) catalogue {
	t.Helper()
	client, root := newMediaClient(t, with...)
	c := catalogue{client: client, user: client.Create(factories.User)}
	c.library = createLibrary(t, client, root, models.LibraryGeneral)
	ctx := client.Context()

	c.ana = models.Creator{Name: "Ana Rose"}
	c.velour = models.Studio{Name: "Velour"}
	c.sunset = models.Tag{Name: "sunset"}
	if err := model.Create(ctx, &c.ana); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &c.velour); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &c.sunset); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.CreatorAlias{CreatorID: c.ana.ID, Alias: "Rosie"}); err != nil {
		t.Fatal(err)
	}

	item := func(path string, kind models.MediaKind, change func(*models.MediaItem)) models.MediaItem {
		processed := time.Now()
		m := models.MediaItem{LibraryID: c.library.ID, Path: path, Kind: kind, Size: 100, ModifiedAt: time.Now(), ProcessedAt: &processed}
		if change != nil {
			change(&m)
		}
		if err := model.Create(ctx, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}

	c.beach = item("beach.jpg", models.MediaPhoto, func(m *models.MediaItem) { m.Rating = new(90); m.Title = new("Golden hour") })
	c.studio = item("studio.jpg", models.MediaPhoto, func(m *models.MediaItem) { m.StudioID = &c.velour.ID; m.Rating = new(40) })
	c.clip = item("clip.mp4", models.MediaVideo, func(m *models.MediaItem) { m.DurationMs = new(int64(600000)) })
	item("pending.jpg", models.MediaPhoto, func(m *models.MediaItem) { m.ProcessedAt = nil; m.StudioID = &c.velour.ID })

	if _, err := model.Sync(ctx, &c.beach, "tags", []int64{c.sunset.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(ctx, &c.beach, "creators", []int64{c.ana.ID}); err != nil {
		t.Fatal(err)
	}

	return c
}

func (c catalogue) get(url string) *webtest.Response {
	return c.client.ActingAs(&c.user).Get(url)
}

func TestTheGridSortsByEachOrder(t *testing.T) {
	c := newCatalogue(t)

	c.get("/library").AssertProp("items.data.0.id", c.clip.ID).AssertProp("items.data.2.id", c.beach.ID)
	c.get("/library?sort=oldest").AssertProp("items.data.0.id", c.beach.ID)
	c.get("/library?sort=rating").AssertProp("items.data.0.id", c.beach.ID).AssertProp("items.data.1.id", c.studio.ID)
	c.get("/library?sort=longest").AssertProp("items.data.0.id", c.clip.ID)
	c.get("/library?sort=random&seed=abc").AssertProp("filters.seed", "abc").AssertPropMissing("items.data.3")
}

func TestTheGridSearchesTitlesTagsCreatorsAndStudios(t *testing.T) {
	c := newCatalogue(t)

	for _, term := range []string{"golden", "SUNSET", "ana", "rosie", "beach"} {
		c.get("/library?q="+term).AssertProp("items.data.0.id", c.beach.ID).AssertPropMissing("items.data.1")
	}
	c.get("/library?q=velour").AssertProp("items.data.0.id", c.studio.ID).AssertPropMissing("items.data.1")
	c.get("/library?q=100%25").AssertPropMissing("items.data.0")
}

func TestTheGridFiltersByRatingAndLibrary(t *testing.T) {
	c := newCatalogue(t)

	c.get("/library?rating=4").AssertProp("items.data.0.id", c.beach.ID).AssertPropMissing("items.data.1")
	c.get("/library?rating=2").AssertPropMissing("items.data.2")
	c.get(fmt.Sprintf("/?library=%d", c.library.ID+1)).AssertPropMissing("items.data.0")
	c.get("/library?show=videos&q=clip").AssertProp("items.data.0.id", c.clip.ID)
}

func TestBrowsePagesListOnlyEntriesWithVisibleItems(t *testing.T) {
	c := newCatalogue(t)

	c.get("/creators").AssertOK().AssertInertia("Catalogue/Index").
		AssertProp("entries.data.0.name", "Ana Rose").
		AssertProp("entries.data.0.items", 1).
		AssertProp("entries.data.0.cover_id", c.beach.ID)
	c.get("/creators?q=rosie").AssertProp("entries.data.0.name", "Ana Rose")
	c.get("/creators?q=nobody").AssertPropMissing("entries.data.0")

	// The waiting item doesn't count until its thumbnail is ready.
	c.get("/studios").AssertProp("entries.data.0.name", "Velour").AssertProp("entries.data.0.items", 1)
	c.get("/tags?sort=name").AssertProp("entries.data.0.name", "sunset")
}

func TestBrowsePagesShowTheirItems(t *testing.T) {
	c := newCatalogue(t)

	c.get(fmt.Sprintf("/creators/%d", c.ana.ID)).AssertOK().AssertInertia("Catalogue/Show").
		AssertProp("subject.name", "Ana Rose").
		AssertProp("subject.aliases.0.alias", "Rosie").
		AssertProp("items.data.0.id", c.beach.ID).
		AssertPropMissing("items.data.1")
	c.get(fmt.Sprintf("/studios/%d", c.velour.ID)).AssertProp("items.data.0.id", c.studio.ID).AssertPropMissing("items.data.1")
	c.get(fmt.Sprintf("/tags/%d?show=videos", c.sunset.ID)).AssertPropMissing("items.data.0")
	c.get("/tags/999999").AssertNotFound()
}

func TestTheViewerStepsWithinTheGridItWasOpenedFrom(t *testing.T) {
	c := newCatalogue(t)

	c.get(fmt.Sprintf("/media/%d", c.studio.ID)).
		AssertProp("next", c.beach.ID).
		AssertProp("previous", c.clip.ID).
		AssertProp("nearby.0.id", c.beach.ID).
		AssertProp("nearby.1.kind", "video")
	c.get(fmt.Sprintf("/media/%d?show=photos", c.beach.ID)).
		AssertProp("next", nil).
		AssertProp("previous", c.studio.ID).
		AssertProp("nearby.0.id", c.studio.ID).
		AssertPropMissing("nearby.1")
	c.get(fmt.Sprintf("/media/%d?sort=oldest&show=photos", c.beach.ID)).
		AssertProp("next", c.studio.ID).
		AssertProp("previous", nil)
}

func TestTheReelPlaysAGridInItsOwnOrder(t *testing.T) {
	c := newCatalogue(t)

	c.get("/reel?show=videos").AssertInertia("Media/Reel").
		AssertProp("items.data.0.id", c.clip.ID).AssertPropMissing("items.data.1").
		AssertProp("filters.show", "videos")
	c.get("/reel?q=golden").AssertProp("items.data.0.creators.0.name", "Ana Rose")
}
