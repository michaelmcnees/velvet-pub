package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestFavoritesArePerPerson(t *testing.T) {
	c := newCatalogue(t)
	sam := c.client.Create(factories.User)
	media := fmt.Sprintf("/media/%d", c.beach.ID)

	c.client.WithoutRedirects().ActingAs(&c.user).Post(media+"/favorite", url.Values{}).AssertFound()
	c.client.WithoutRedirects().ActingAs(&c.user).Post(media+"/favorite", url.Values{}).AssertFound()
	c.client.AssertDatabaseCount("favorites", 1)

	c.get(media).AssertProp("favorite", true)
	c.client.ActingAs(&sam).Get(media).AssertProp("favorite", false)

	c.get("/lists/favorites").AssertOK().AssertInertia("Lists/Show").
		AssertProp("list.name", "Favorites").
		AssertProp("items.data.0.id", c.beach.ID).
		AssertPropMissing("items.data.1")
	c.client.ActingAs(&sam).Get("/lists/favorites").AssertPropMissing("items.data.0")
	c.get("/lists").AssertProp("favorites.items", 1).AssertProp("favorites.cover_id", c.beach.ID)

	c.client.WithoutRedirects().ActingAs(&c.user).Delete(media + "/favorite").AssertFound()
	c.client.AssertDatabaseCount("favorites", 0)
}

func TestPeopleKeepPrivateLists(t *testing.T) {
	c := newCatalogue(t)
	sam := c.client.Create(factories.User)

	c.client.WithoutRedirects().ActingAs(&c.user).Post("/lists", url.Values{"name": {"Watch later"}}).AssertFound()
	var list models.List
	list, err := model.Query[models.List]().WhereEq("name", "Watch later").First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("/lists/%d", list.ID)

	c.client.WithoutRedirects().ActingAs(&c.user).Post(base+"/items", url.Values{
		"media_item_ids[]": {fmt.Sprint(c.beach.ID), fmt.Sprint(c.clip.ID)},
	}).AssertFound()
	c.client.WithoutRedirects().ActingAs(&c.user).Post(base+"/items", url.Values{"media_item_ids[]": {fmt.Sprint(c.beach.ID)}}).AssertFound()
	c.client.AssertDatabaseCount("list_items", 2)

	c.get(base).AssertOK().AssertProp("list.name", "Watch later").
		AssertProp("items.data.0.id", c.clip.ID).
		AssertProp("items.data.1.id", c.beach.ID)
	c.get("/lists").AssertProp("lists.0.name", "Watch later").AssertProp("lists.0.items", 2)
	c.get(fmt.Sprintf("/media/%d", c.beach.ID)).AssertProp("lists.0.has", true)
	c.get(fmt.Sprintf("/media/%d", c.studio.ID)).AssertProp("lists.0.has", false)

	// Someone else's list doesn't exist as far as Sam can tell, even through grid filters.
	c.client.ActingAs(&sam).Get(base).AssertNotFound()
	c.client.WithoutRedirects().ActingAs(&sam).Post(base+"/items", url.Values{"media_item_ids[]": {fmt.Sprint(c.studio.ID)}}).AssertNotFound()
	c.client.ActingAs(&sam).Get(fmt.Sprintf("/?list=%d", list.ID)).AssertPropMissing("items.data.0")
	c.client.ActingAs(&sam).Get("/lists").AssertPropMissing("lists.0")

	c.client.WithoutRedirects().ActingAs(&c.user).Delete(fmt.Sprintf("%s/items/%d", base, c.clip.ID)).AssertFound()
	c.client.WithoutRedirects().ActingAs(&c.user).Put(base, url.Values{"name": {"Tonight"}}).AssertFound()
	c.client.AssertDatabaseHas("lists", map[string]any{"id": list.ID, "name": "Tonight"})

	c.client.WithoutRedirects().ActingAs(&c.user).Delete(base).AssertRedirect("/lists")
	c.client.AssertDatabaseCount("list_items", 0)
	c.client.AssertDatabaseCount("media_items", 4)
}

func TestANewListCanStartWithTheItemBeingViewed(t *testing.T) {
	c := newCatalogue(t)

	c.client.WithoutRedirects().ActingAs(&c.user).Post("/lists", url.Values{
		"name":             {"Date night"},
		"media_item_ids[]": {fmt.Sprint(c.studio.ID)},
	}).AssertFound()
	c.client.AssertDatabaseCount("list_items", 1)

	// The same name again, in any case, adds to that list instead of making another.
	c.client.WithoutRedirects().ActingAs(&c.user).Post("/lists", url.Values{
		"name":             {"date NIGHT"},
		"media_item_ids[]": {fmt.Sprint(c.beach.ID)},
	}).AssertFound()
	c.client.AssertDatabaseCount("lists", 1)
	c.client.AssertDatabaseCount("list_items", 2)

	c.client.From("/lists").ActingAs(&c.user).Post("/lists", url.Values{"name": {""}}).AssertRedirectBackWithErrors("name")
}
