package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func TestMatchesOnlyRevealSharedYeses(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()
	ctx := c.client.Context()

	ids, err := db.Select[int64](ctx, "select id from wishes order by id limit 4")
	if err != nil || len(ids) < 4 {
		t.Fatalf("starter list = %v, %v", ids, err)
	}
	answer := func(user models.User, id int64, value string) {
		client.ActingAs(&user).Post("/together/games/wishes/answers", url.Values{"wish_id": {strconv.FormatInt(id, 10)}, "answer": {value}}).AssertFound()
	}
	answer(c.user, ids[0], "yes")
	answer(partner, ids[0], "yes")
	answer(c.user, ids[1], "maybe")
	answer(partner, ids[1], "yes")
	answer(c.user, ids[2], "yes")
	answer(partner, ids[2], "no")
	answer(c.user, ids[3], "yes")

	c.get("/together/games/wishes/matches").
		AssertProp("partner.id", partner.ID).AssertProp("theirs", 3).
		AssertProp("matches.0.id", ids[0]).AssertProp("matches.0.both", true).
		AssertProp("matches.1.id", ids[1]).AssertProp("matches.1.both", false).
		AssertPropMissing("matches.2")

	client.ActingAs(&partner).Get("/together/games/wishes").AssertProp("wishes.2.answer", "no").AssertProp("wishes.3.answer", nil)

	answer(c.user, ids[0], "")
	c.get("/together/games/wishes/matches").AssertProp("matches.0.id", ids[1]).AssertPropMissing("matches.1")
	client.ActingAs(&c.user).Post("/together/games/wishes/answers", url.Values{"wish_id": {strconv.FormatInt(ids[0], 10)}, "answer": {"always"}}).AssertInvalid("answer")
}

func TestCustomIdeasJoinTheSharedList(t *testing.T) {
	c := newCatalogue(t)
	partner := c.client.Create(factories.User)
	client := c.client.WithoutRedirects()

	client.ActingAs(&c.user).Post("/together/games/wishes", url.Values{"category": {"Places"}, "text": {"The hot tub"}}).AssertFound()
	id, err := db.SelectOne[int64](c.client.Context(), "select id from wishes where text = 'The hot tub'")
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&partner).Delete("/together/games/wishes/" + strconv.FormatInt(id, 10)).AssertForbidden()
	client.ActingAs(&c.user).Delete("/together/games/wishes/" + strconv.FormatInt(id, 10)).AssertFound()
	c.client.AssertDatabaseMissing("wishes", db.Values{"id": id})

	c.get("/together/games").AssertOK().AssertProp("answered", 0)
	c.get("/together/games/dice").AssertOK()
}
