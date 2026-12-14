package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestDateNightsBringOnlySharedIdeasAndVisibleToys(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()
	ctx := c.client.Context()

	wishes, err := db.Select[int64](ctx, "select id from wishes order by id limit 2")
	if err != nil {
		t.Fatal(err)
	}
	for _, user := range []models.User{c.user, partner} {
		client.ActingAs(&user).Post("/together/games/wishes/answers", url.Values{"wish_id": {strconv.FormatInt(wishes[0], 10)}, "answer": {"yes"}}).AssertFound()
	}
	client.ActingAs(&c.user).Post("/together/games/wishes/answers", url.Values{"wish_id": {strconv.FormatInt(wishes[1], 10)}, "answer": {"yes"}}).AssertFound()

	theirs := models.Toy{UserID: partner.ID, Name: "Hidden", Kind: "other", Private: true}
	if err := model.Create(ctx, &theirs); err != nil {
		t.Fatal(err)
	}

	c.get("/together/dates/create").AssertProp("wishes.0.id", wishes[0]).AssertPropMissing("wishes.1").AssertPropMissing("toys.0")

	client.ActingAs(&c.user).Post("/together/dates", url.Values{
		"planned_on": {"2030-01-04"}, "title": {"Hotel night"}, "private": {"false"},
		"wish_ids[]": {strconv.FormatInt(wishes[0], 10), strconv.FormatInt(wishes[1], 10)},
		"toy_ids[]":  {strconv.FormatInt(theirs.ID, 10)},
	}).AssertFound()

	night, err := model.Query[models.DateNight]().With("wishes", "toys").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(night.Wishes) != 1 || night.Wishes[0].ID != wishes[0] || len(night.Toys) != 0 {
		t.Fatalf("night = %+v", night)
	}

	client.ActingAs(&partner).Get("/together").AssertProp("dates.0.id", night.ID)
	client.ActingAs(&partner).Get("/together/dates").AssertProp("upcoming.0.title", "Hotel night")
	client.ActingAs(&partner).Delete("/together/dates/" + strconv.FormatInt(night.ID, 10)).AssertForbidden()
}

func TestPromptCardDecks(t *testing.T) {
	c := newCatalogue(t)
	c.get("/together/games/cards?deck=tease").AssertProp("deck", "tease").AssertProp("cards.0.deck", "tease")
	c.get("/together/games/cards?deck=nope").AssertProp("deck", "talk")
	c.client.WithoutRedirects().ActingAs(&c.user).Post("/together/games/cards", url.Values{"deck": {"dream"}, "text": {"A cabin with a fireplace"}}).AssertFound()
	c.client.AssertDatabaseHas("prompt_cards", db.Values{"deck": "dream", "text": "A cabin with a fireplace", "user_id": c.user.ID})
}
