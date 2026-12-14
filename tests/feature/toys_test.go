package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func TestToysStayPrivateUntilShared(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()

	client.ActingAs(&c.user).Upload("/together/toys", url.Values{
		"name": {"Velvet wand"}, "kind": {"wand"}, "material": {"silicone"}, "private": {"true"},
	}, webtest.FakeImage("photo", "wand.png", 32, 32)).AssertFound()

	toy, err := model.Query[models.Toy]().First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if toy.PhotoPath == nil || toy.Material == nil || *toy.Material != "silicone" {
		t.Fatalf("toy = %+v", toy)
	}
	path := "/together/toys/" + strconv.FormatInt(toy.ID, 10)

	c.get(path).AssertOK().AssertProp("toy.name", "Velvet wand").AssertProp("mine", true)
	client.ActingAs(&c.user).Get(path + "/photo").AssertOK()
	client.ActingAs(&partner).Get(path).AssertNotFound()
	client.ActingAs(&partner).Get(path + "/photo").AssertNotFound()
	client.ActingAs(&partner).Post(path+"/uses", nil).AssertNotFound()
	client.ActingAs(&partner).Get("/together/toys").AssertPropMissing("toys.0")

	client.ActingAs(&c.user).Post(path, url.Values{"name": {"Velvet wand"}, "kind": {"wand"}, "private": {"false"}}).AssertFound()
	client.ActingAs(&partner).Get("/together").AssertProp("toys.0.id", toy.ID)
	client.ActingAs(&partner).Post(path+"/uses", nil).AssertFound()
	c.client.AssertDatabaseMissing("toys", db.Values{"id": toy.ID, "last_used_on": nil})
	client.ActingAs(&partner).Post(path, url.Values{"name": {"Mine now"}, "kind": {"wand"}}).AssertForbidden()
	client.ActingAs(&partner).Delete(path).AssertForbidden()
}

func TestWishlistAndDiaryLinks(t *testing.T) {
	c := newCatalogue(t)
	queue := queuetest.New(c.client)
	client := c.client.WithoutRedirects()
	client.ActingAs(&c.user).Post("/together/toys", url.Values{"name": {"Glass plug"}, "kind": {"plug"}, "wishlist": {"true"}, "url": {"https://example.com/plug"}}).AssertFound()
	client.ActingAs(&c.user).Post("/together/toys", url.Values{"name": {"Cuffs"}, "kind": {"restraints"}}).AssertFound()
	client.ActingAs(&c.user).Post("/together/toys", url.Values{"name": {"Bad"}, "kind": {"spaceship"}, "url": {"ftp://x"}}).AssertInvalid("kind", "url")

	queue.AssertPushedTimes[jobs.CheckToyPrice](1)
	c.get("/together/toys?wishlist=true").AssertProp("toys.0.name", "Glass plug").AssertPropMissing("toys.1")
	c.get("/together/toys").AssertProp("toys.0.name", "Cuffs").AssertPropMissing("toys.1")

	cuffs, err := model.Query[models.Toy]().WhereEq("name", "Cuffs").First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.get("/together/diary/create").AssertProp("toys.0.id", cuffs.ID).AssertPropMissing("toys.1")

	client.ActingAs(&c.user).Post("/together/diary", url.Values{
		"happened_on": {"2026-12-12"}, "body": {"Tied up in knots"}, "toy_ids[]": {strconv.FormatInt(cuffs.ID, 10)},
	}).AssertFound()

	c.get("/together/toys/"+strconv.FormatInt(cuffs.ID, 10)).AssertProp("entries.0.body", "Tied up in knots")
	cuffs, _ = model.Query[models.Toy]().WhereEq("id", cuffs.ID).First(c.client.Context())
	if cuffs.LastUsedOn == nil || !cuffs.LastUsedOn.Equal(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("last used = %v", cuffs.LastUsedOn)
	}
}
