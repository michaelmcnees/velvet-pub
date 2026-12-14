package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/jobs"
	"app/models"
)

func priced(amount string) string {
	return `<html><head><script type="application/ld+json">{"@type":"Product","name":"Glass plug",
		"offers":[{"@type":"Offer","price":"` + amount + `","priceCurrency":"usd"},{"@type":"Offer","price":"99.00"}]}</script></head></html>`
}

func TestWishlistPricesAreCheckedForDrops(t *testing.T) {
	c := newCatalogue(t)
	ctx := c.client.Context()
	link := "https://shop.example.com/products/glass-plug"
	toy := models.Toy{UserID: c.user.ID, Name: "Glass plug", Kind: "plug", Wishlist: true, URL: &link}
	if err := model.Create(ctx, &toy); err != nil {
		t.Fatal(err)
	}

	amount := "49.99"
	httpclienttest.New(c.client).
		Respond("shop.example.com/*", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.Text(priced(amount)).WithHeader("Content-Type", "text/html")
		})).
		PreventStrayRequests()
	if err := (jobs.CheckToyPrice{ToyID: toy.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	c.client.AssertDatabaseHas("toys", db.Values{"id": toy.ID, "price_cents": 4999, "currency": "USD", "price_dropped_at": nil})

	amount = "$39.50"
	if err := (jobs.CheckToyPrice{ToyID: toy.ID}).Handle(ctx); err != nil {
		t.Fatal(err)
	}
	c.client.AssertDatabaseHas("toys", db.Values{"id": toy.ID, "price_cents": 3950, "previous_price_cents": 4999})
	c.get("/").AssertInertia("Dashboard").AssertProp("sales.0.id", toy.ID)
}

func TestDashboardCountsPartnerAnswersWithoutRevealingThem(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()
	ids, err := db.Select[int64](c.client.Context(), "select id from wishes order by id limit 3")
	if err != nil {
		t.Fatal(err)
	}
	post := func(user models.User, id int64, answer string) {
		client.ActingAs(&user).Post("/together/games/wishes/answers", url.Values{"wish_id": {strconv.FormatInt(id, 10)}, "answer": {answer}}).AssertFound()
	}
	post(partner, ids[0], "yes")
	post(partner, ids[1], "no")
	post(partner, ids[2], "maybe")
	post(c.user, ids[0], "yes")

	c.get("/").
		AssertProp("partners.0.answered", 3).
		AssertProp("partners.0.new_matches", 1).
		AssertPropMissing("partners.0.answers").
		AssertProp("latest.0.id", c.clip.ID)
}
