package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestDetailsCanBeEdited(t *testing.T) {
	c := newCatalogue(t)
	base := fmt.Sprintf("/media/%d", c.beach.ID)

	c.client.WithoutRedirects().ActingAs(&c.user).Put(base, url.Values{
		"title":      {"  Low tide  "},
		"details":    {"Shot on film."},
		"date":       {"2024-07-01"},
		"rating":     {"3"},
		"studio":     {"velour"},
		"creators[]": {"Ana Rose", "Mila Noir"},
		"tags[]":     {"Beach", "beach", "golden"},
	}).AssertFound()

	item, err := model.Query[models.MediaItem]().With("tags", "creators").Find(c.client.Context(), c.beach.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *item.Title != "Low tide" || *item.Details != "Shot on film." || *item.Rating != 60 || *item.StudioID != c.velour.ID {
		t.Fatalf("details not saved: %+v", item)
	}
	if item.Date.Format("2006-01-02") != "2024-07-01" {
		t.Fatalf("date = %v", item.Date)
	}
	if len(item.Creators) != 2 || len(item.Tags) != 2 {
		t.Fatalf("creators %d, tags %d", len(item.Creators), len(item.Tags))
	}
	c.client.AssertDatabaseCount("studios", 1)
	c.client.AssertDatabaseHas("creators", map[string]any{"name": "Mila Noir"})

	// Clearing everything leaves the item bare rather than deleting anything shared.
	c.client.WithoutRedirects().ActingAs(&c.user).Put(base, url.Values{"rating": {"0"}}).AssertFound()
	c.get(base).AssertProp("item.rating", nil).AssertProp("item.studio_id", nil).AssertPropMissing("item.tags.0")
	c.client.AssertDatabaseHas("tags", map[string]any{"name": "sunset"})

	c.client.From(base).ActingAs(&c.user).Put(base, url.Values{"rating": {"9"}, "date": {"July"}}).
		AssertRedirectBackWithErrors("rating", "date")
}

func TestManyItemsCanBeEditedAtOnce(t *testing.T) {
	c := newCatalogue(t)
	ids := url.Values{"media_item_ids[]": {fmt.Sprint(c.beach.ID), fmt.Sprint(c.clip.ID)}}

	form := url.Values{"add_tags[]": {"summer"}, "add_creators[]": {"Ana Rose"}, "rating": {"5"}}
	for k, v := range ids {
		form[k] = v
	}
	c.client.From("/").ActingAs(&c.user).Put("/media/batch", form).AssertRedirectBackWithoutErrors()

	c.get("/library?q=summer").AssertProp("items.data.0.id", c.clip.ID).AssertProp("items.data.1.id", c.beach.ID)
	c.get(fmt.Sprintf("/creators/%d", c.ana.ID)).AssertProp("items.data.0.id", c.clip.ID)
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.clip.ID, "rating": 100})
	// Fields the batch didn't mention stay as they were.
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.studio.ID, "rating": 40})
	c.get("/library?q=sunset").AssertProp("items.data.0.id", c.beach.ID)

	form = url.Values{"remove_tags[]": {"SUNSET", "summer"}, "studio": {""}}
	for k, v := range ids {
		form[k] = v
	}
	c.client.From("/").ActingAs(&c.user).Put("/media/batch", form).AssertRedirectBackWithoutErrors()
	c.get("/library?q=sunset").AssertPropMissing("items.data.0")
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.beach.ID, "rating": 100})
}

func TestTrashMovesFilesAsideAndCanBeUndone(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryGeneral)
	member := client.Create(factories.User)
	admin := client.Create(factories.Admin)
	item, err := model.Query[models.MediaItem]().With("library").Find(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	original := actions.MediaFilePath(&item)
	ids := url.Values{"media_item_ids[]": {fmt.Sprint(id)}}

	client.WithoutRedirects().ActingAs(&member).Post("/trash", ids).AssertFound()
	if _, err := os.Stat(original); !os.IsNotExist(err) {
		t.Fatalf("original still there: %v", err)
	}
	trashed := filepath.Join(item.Library.Path, actions.TrashFolder, fmt.Sprint(id), "beach.jpg")
	if _, err := os.Stat(trashed); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&member).Get("/library").AssertPropMissing("items.data.0")
	client.ActingAs(&member).Get("/trash").AssertProp("items.data.0.id", id)
	client.ActingAs(&member).Get(fmt.Sprintf("/media/%d/file", id)).AssertOK()

	// A rescan neither marks the trashed file missing nor picks it up again from the trash folder.
	result, err := actions.ScanLibrary(client.Context(), item.Library)
	if err != nil {
		t.Fatal(err)
	}
	if result.Missing != 0 || result.Added != 0 {
		t.Fatalf("scan saw the trash: %+v", result)
	}

	client.WithoutRedirects().ActingAs(&member).Post("/trash/restorations", ids).AssertFound()
	if _, err := os.Stat(original); err != nil {
		t.Fatalf("not restored: %v", err)
	}
	client.ActingAs(&member).Get("/library").AssertProp("items.data.0.id", id)

	// Only items in the trash can be deleted, and only by an admin.
	client.WithoutRedirects().ActingAs(&admin).Post("/trash/deletions", ids).AssertFound()
	client.AssertDatabaseCount("media_items", 1)

	client.WithoutRedirects().ActingAs(&member).Post("/trash", ids).AssertFound()
	client.ActingAs(&member).Post("/trash/deletions", url.Values{"all": {"1"}}).AssertForbidden()
	client.WithoutRedirects().ActingAs(&admin).Post("/trash/deletions", url.Values{"all": {"1"}}).AssertFound()
	client.AssertDatabaseCount("media_items", 0)
	if _, err := os.Stat(trashed); !os.IsNotExist(err) {
		t.Fatalf("trash file left behind: %v", err)
	}
}

func TestTrashEmptiesItselfAfterThirtyDays(t *testing.T) {
	client, id := processedPhoto(t, models.LibraryGeneral)
	if _, err := actions.TrashItems(client.Context(), []int64{id}); err != nil {
		t.Fatal(err)
	}

	client.Travel(29 * 24 * time.Hour)
	if err := (jobs.EmptyExpiredTrash{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("media_items", 1)

	client.Travel(2 * 24 * time.Hour)
	if err := (jobs.EmptyExpiredTrash{}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("media_items", 0)
}

func TestSuggestionsCompleteNames(t *testing.T) {
	c := newCatalogue(t)

	c.get("/suggestions?kind=creators&q=an").AssertOK().AssertJSON([]string{"Ana Rose"})
	c.get("/suggestions?kind=users&q=a").AssertJSON([]string{})
}
