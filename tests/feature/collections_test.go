package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func newCollection(t *testing.T, c catalogue, owner *models.User, values url.Values) models.Collection {
	t.Helper()
	c.client.WithoutRedirects().ActingAs(owner).Post("/collections", values).AssertFound()

	collection, err := model.Query[models.Collection]().WhereEq("name", values.Get("name")).First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return collection
}

func TestCollectionsAreSharedWithChosenPeople(t *testing.T) {
	c := newCatalogue(t)
	sam := c.client.Create(factories.User)
	guest := c.client.Create(factories.User)

	collection := newCollection(t, c, &c.user, url.Values{
		"name":             {"Honeymoon"},
		"description":      {"Two weeks in Lisbon."},
		"media_item_ids[]": {fmt.Sprint(c.beach.ID), fmt.Sprint(c.clip.ID)},
	})
	base := fmt.Sprintf("/collections/%d", collection.ID)
	c.client.AssertDatabaseCount("collection_items", 2)

	c.get(base).AssertOK().AssertInertia("Collections/Show").
		AssertProp("collection.name", "Honeymoon").
		AssertProp("can.own", true).
		AssertProp("items.data.0.id", c.clip.ID).
		AssertProp("items.data.1.id", c.beach.ID).
		AssertPropMissing("items.data.2")
	c.client.ActingAs(&sam).Get(base).AssertNotFound()
	c.client.ActingAs(&sam).Get(fmt.Sprintf("/?collection=%d", collection.ID)).AssertPropMissing("items.data.0")

	shares := map[string]any{"shares": []map[string]any{
		{"user_id": sam.ID, "permission": "contribute"},
		{"user_id": guest.ID, "permission": "view"},
	}}
	c.client.WithoutRedirects().ActingAs(&c.user).PutJSON(base+"/shares", shares).AssertFound()
	c.client.AssertDatabaseCount("collection_shares", 2)

	c.client.ActingAs(&sam).Get(base).AssertOK().AssertProp("can.contribute", true).AssertProp("can.manage", false)
	c.client.ActingAs(&sam).Get("/collections").AssertProp("collections.0.name", "Honeymoon").
		AssertProp("collections.0.items", 2).
		AssertProp("collections.0.shared", 2)

	// Sam may add and remove items but not rename, re-share or delete.
	c.client.WithoutRedirects().ActingAs(&sam).Post(base+"/items", url.Values{"media_item_ids[]": {fmt.Sprint(c.studio.ID)}}).AssertFound()
	c.client.WithoutRedirects().ActingAs(&sam).Delete(fmt.Sprintf("%s/items/%d", base, c.clip.ID)).AssertFound()
	c.client.AssertDatabaseCount("collection_items", 2)
	c.client.ActingAs(&sam).Put(base, url.Values{"name": {"Mine now"}}).AssertForbidden()
	c.client.ActingAs(&sam).Delete(base).AssertForbidden()

	c.client.ActingAs(&guest).Post(base+"/items", url.Values{"media_item_ids[]": {fmt.Sprint(c.clip.ID)}}).AssertForbidden()
	c.client.ActingAs(&guest).Get(fmt.Sprintf("/media/%d", c.beach.ID)).AssertPropMissing("collections.0")
	c.client.ActingAs(&sam).Get(fmt.Sprintf("/media/%d", c.beach.ID)).AssertProp("collections.0.has", true)

	c.client.WithoutRedirects().ActingAs(&c.user).Delete(base).AssertRedirect("/collections")
	c.client.AssertDatabaseCount("collection_items", 0)
	c.client.AssertDatabaseCount("media_items", 4)
}

func TestSmartCollectionsFillThemselves(t *testing.T) {
	c := newCatalogue(t)

	filters := map[string]any{
		"name":    "Rated photos",
		"smart":   true,
		"filters": map[string]any{"show": "photos", "rating": 2, "sort": "rating", "list": 5},
	}
	c.client.WithoutRedirects().ActingAs(&c.user).PostJSON("/collections", filters).AssertFound()
	collection, err := model.Query[models.Collection]().WhereEq("name", "Rated photos").First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/collections/%d", collection.ID)

	c.get(base).AssertProp("items.data.0.id", c.studio.ID).
		AssertProp("items.data.1.id", c.beach.ID).
		AssertPropMissing("items.data.2").
		AssertProp("can.contribute", false)
	c.get(base+"?sort=rating").AssertProp("items.data.0.id", c.beach.ID)
	c.get(base+"?q=golden").AssertProp("items.data.0.id", c.beach.ID).AssertPropMissing("items.data.1")
	c.get("/collections").AssertProp("collections.0.smart", true).AssertProp("collections.0.items", 2)

	c.client.ActingAs(&c.user).Post(base+"/items", url.Values{"media_item_ids[]": {fmt.Sprint(c.clip.ID)}}).AssertForbidden()
}
