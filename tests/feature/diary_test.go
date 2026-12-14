package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestDiaryEntriesArePrivateUntilShared(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()

	client.ActingAs(&c.user).Post("/together/diary", url.Values{
		"happened_on":      {"2026-12-12"},
		"title":            {"Just us"},
		"body":             {"Candles, then the beach set."},
		"mood":             {"tender"},
		"private":          {"true"},
		"media_item_ids[]": {strconv.FormatInt(c.beach.ID, 10)},
	}).AssertFound()

	entry, err := model.Query[models.DiaryEntry]().With("media").First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entry.Media) != 1 || entry.Media[0].ID != c.beach.ID || entry.Mood == nil || *entry.Mood != "tender" {
		t.Fatalf("entry = %+v", entry)
	}
	path := "/together/diary/" + strconv.FormatInt(entry.ID, 10)

	c.get(path).AssertOK().AssertProp("entry.title", "Just us").AssertProp("mine", true)
	client.ActingAs(&partner).Get(path).AssertNotFound()
	client.ActingAs(&partner).Get("/together/diary").AssertOK().AssertPropMissing("entries.data.0")

	client.ActingAs(&c.user).Put(path, url.Values{
		"happened_on": {"2026-12-12"},
		"title":       {"Just us"},
		"private":     {"false"},
	}).AssertFound()

	client.ActingAs(&partner).Get(path).AssertOK().AssertProp("mine", false).AssertPropMissing("entry.media.0")
	client.ActingAs(&partner).Get("/together/diary?whose=shared").AssertProp("entries.data.0.id", entry.ID)
	client.ActingAs(&partner).Get("/together/diary?whose=mine").AssertPropMissing("entries.data.0")
	client.ActingAs(&partner).Get("/together").AssertOK().AssertProp("recent.0.id", entry.ID)

	client.ActingAs(&partner).Put(path, url.Values{"happened_on": {"2026-12-12"}}).AssertForbidden()
	client.ActingAs(&partner).Delete(path).AssertForbidden()
	client.ActingAs(&c.user).Delete(path).AssertRedirect("/together/diary")
	c.get(path).AssertNotFound()
}

func TestDiaryFormPrefillsSelectedMedia(t *testing.T) {
	c := newCatalogue(t)
	c.get("/together/diary/create?media[]="+strconv.FormatInt(c.clip.ID, 10)).AssertOK().AssertProp("media.0.id", c.clip.ID)
	c.client.ActingAs(&c.user).Post("/together/diary", url.Values{"body": {"no day"}}).AssertInvalid("happened_on")
}
