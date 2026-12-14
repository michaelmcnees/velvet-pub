package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func hashed(t *testing.T, c catalogue, path string, oshash string, phash int64, width int) models.MediaItem {
	t.Helper()
	processed := time.Now()
	item := models.MediaItem{
		LibraryID: c.library.ID, Path: path, Kind: models.MediaPhoto, Size: int64(width), ModifiedAt: processed,
		ProcessedAt: &processed, Oshash: &oshash, Phash: &phash, Width: &width, Height: &width,
	}
	if err := model.Create(c.client.Context(), &item); err != nil {
		t.Fatal(err)
	}

	return item
}

func TestDuplicatesAreFoundByHashAndByLook(t *testing.T) {
	c := newCatalogue(t)
	original := hashed(t, c, "a.jpg", "aaaa", 0x0F0F0F0F0F0F0F0F, 4000)
	copied := hashed(t, c, "copy/a.jpg", "aaaa", 0x0F0F0F0F0F0F0F0F, 4000)
	resized := hashed(t, c, "a-small.jpg", "bbbb", 0x0F0F0F0F0F0F0F0E^0x0300, 1200) // three bits off
	cousin := hashed(t, c, "a-edit.jpg", "cccc", 0x0F0F0F0F0F0F0F0F^0x7F, 900)      // seven bits off
	hashed(t, c, "other.jpg", "dddd", 0x7070707070707070, 4000)

	exact, err := actions.FindDuplicates(c.client.Context(), actions.SimilarityExact)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(exact) != fmt.Sprint([][]int64{{original.ID, copied.ID}}) {
		t.Fatalf("exact = %v", exact)
	}

	close, _ := actions.FindDuplicates(c.client.Context(), actions.SimilarityClose)
	if fmt.Sprint(close) != fmt.Sprint([][]int64{{original.ID, copied.ID, resized.ID}}) {
		t.Fatalf("close = %v", close)
	}

	loose, _ := actions.FindDuplicates(c.client.Context(), actions.SimilarityLoose)
	if fmt.Sprint(loose) != fmt.Sprint([][]int64{{original.ID, copied.ID, resized.ID, cousin.ID}}) {
		t.Fatalf("loose = %v", loose)
	}

	c.get("/duplicates").AssertOK().AssertInertia("Duplicates/Index").
		AssertProp("total", 1).
		AssertProp("groups.0.keep", original.ID).
		AssertProp("groups.0.items.2.id", resized.ID)
}

func TestKeepingADuplicateMergesTheCopies(t *testing.T) {
	c := newCatalogue(t)
	keep := hashed(t, c, "a.jpg", "aaaa", 1, 4000)
	copied := hashed(t, c, "b.jpg", "aaaa", 1, 1000)

	ctx := c.client.Context()
	copied.Rating, copied.Title = new(80), new("Morning")
	if err := model.Save(ctx, &copied); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Sync(ctx, &copied, "tags", []int64{c.sunset.ID}); err != nil {
		t.Fatal(err)
	}
	c.client.WithoutRedirects().ActingAs(&c.user).Post(fmt.Sprintf("/media/%d/favorite", copied.ID), url.Values{}).AssertFound()

	c.client.WithoutRedirects().ActingAs(&c.user).Post("/duplicates/resolutions", url.Values{
		"keep":             {fmt.Sprint(keep.ID)},
		"media_item_ids[]": {fmt.Sprint(keep.ID), fmt.Sprint(copied.ID)},
	}).AssertFound()

	c.client.AssertDatabaseHas("media_items", map[string]any{"id": keep.ID, "rating": 80, "title": "Morning", "trashed_at": nil})
	c.client.AssertDatabaseHas("media_item_tag", map[string]any{"media_item_id": keep.ID, "tag_id": c.sunset.ID})
	c.client.AssertDatabaseHas("favorites", map[string]any{"media_item_id": keep.ID, "user_id": c.user.ID})
	trashed, _ := model.Find[models.MediaItem](ctx, copied.ID)
	if trashed.TrashedAt == nil {
		t.Fatal("copy was not trashed")
	}
	c.get("/duplicates").AssertProp("total", 0)
}

func TestEveryExactCopyCanBeResolvedAtOnce(t *testing.T) {
	c := newCatalogue(t)
	first := hashed(t, c, "a.jpg", "aaaa", 0x0F0F0F0F0F0F0F0F, 4000)
	firstCopy := hashed(t, c, "copy/a.jpg", "aaaa", 0x0F0F0F0F0F0F0F0F, 4000)
	small := hashed(t, c, "b-small.jpg", "bbbb", 0x7070707070707070, 1200)
	big := hashed(t, c, "b.jpg", "bbbb", 0x7070707070707070, 3000)
	third := hashed(t, c, "copy/b.jpg", "bbbb", 0x7070707070707070, 1200)
	lookalike := hashed(t, c, "a-small.jpg", "cccc", 0x0F0F0F0F0F0F0F0E, 1000)
	if _, err := model.Sync(c.client.Context(), &small, "tags", []int64{c.sunset.ID}); err != nil {
		t.Fatal(err)
	}

	c.get("/duplicates").AssertProp("exact.groups", 2).AssertProp("exact.copies", 3)
	c.client.WithoutRedirects().ActingAs(&c.user).Post("/duplicates/exact-resolutions", url.Values{}).AssertFound()

	for _, kept := range []models.MediaItem{first, big, lookalike} {
		c.client.AssertDatabaseHas("media_items", map[string]any{"id": kept.ID, "trashed_at": nil})
	}
	for _, copied := range []models.MediaItem{firstCopy, small, third} {
		c.client.AssertDatabaseMissing("media_items", map[string]any{"id": copied.ID, "trashed_at": nil})
	}
	c.client.AssertDatabaseHas("media_item_tag", map[string]any{"media_item_id": big.ID, "tag_id": c.sunset.ID})
	c.get("/duplicates").AssertProp("exact.copies", 0).AssertProp("total", 1)
}

func TestLookalikesCanBeDismissed(t *testing.T) {
	c := newCatalogue(t)
	a := hashed(t, c, "a.jpg", "aaaa", 0xFF00FF, 100)
	b := hashed(t, c, "b.jpg", "bbbb", 0xFE00FF, 100)

	c.get("/duplicates").AssertProp("total", 1)
	c.client.WithoutRedirects().ActingAs(&c.user).Post("/duplicates/dismissals", url.Values{
		"media_item_ids[]": {fmt.Sprint(b.ID), fmt.Sprint(a.ID)},
	}).AssertFound()
	c.get("/duplicates").AssertProp("total", 0)
	c.get("/duplicates?match=exact").AssertProp("total", 0)
}

func TestLookalikesDontChainIntoOneHugeGroup(t *testing.T) {
	c := newCatalogue(t)
	a := hashed(t, c, "a.jpg", "a", 0xF0F0F0, 100)
	b := hashed(t, c, "b.jpg", "b", 0xF0F0FF, 100)
	hashed(t, c, "c.jpg", "c", 0xF0FFFF, 100) // close to b, but eight bits from a

	close, err := actions.FindDuplicates(c.client.Context(), actions.SimilarityClose)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(close) != fmt.Sprint([][]int64{{a.ID, b.ID}}) {
		t.Fatalf("close = %v", close)
	}
}

func TestFlatPicturesOnlyMatchAsExactCopies(t *testing.T) {
	c := newCatalogue(t)
	hashed(t, c, "black.jpg", "a", 0x0, 100)
	hashed(t, c, "dark.jpg", "b", 0x1, 100)

	loose, err := actions.FindDuplicates(c.client.Context(), actions.SimilarityLoose)
	if err != nil {
		t.Fatal(err)
	}
	if len(loose) != 0 {
		t.Fatalf("loose = %v", loose)
	}
}
