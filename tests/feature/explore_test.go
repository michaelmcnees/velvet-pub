package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
)

func TestExploreMarksStayPrivateUntilBothWantTheSameThing(t *testing.T) {
	client, _ := newMediaClient(t)
	alex := client.Create(factories.User)
	sam := client.Create(factories.User)

	client.WithoutRedirects().ActingAs(&alex).Put("/together/explore/lotus/marks", url.Values{"want": {"true"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Put("/together/explore/spooning/marks", url.Values{"loved": {"true"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Put("/together/explore/..%2Fx/marks", url.Values{"want": {"true"}}).AssertNotFound()
	client.AssertDatabaseCount("intimacy_marks", 2)

	// Alex's one-sided want stays his.
	client.ActingAs(&sam).Get("/together/explore").AssertOK().AssertInertia("Explore/Index").
		AssertPropMissing("marks.0").AssertPropMissing("shared.0")
	client.ActingAs(&alex).Get("/together/explore").AssertPropMissing("shared.0")

	client.WithoutRedirects().ActingAs(&sam).Put("/together/explore/lotus/marks", url.Values{"want": {"true"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&sam).Put("/together/explore/spooning/marks", url.Values{"want": {"true"}}).AssertFound()
	client.ActingAs(&alex).Get("/together/explore").AssertProp("shared.0", "lotus").AssertPropMissing("shared.1")
	client.ActingAs(&sam).Get("/together/explore/lotus").AssertOK().AssertInertia("Explore/Show").
		AssertProp("shared.0", "lotus").AssertProp("marks.0.want", true)
	client.ActingAs(&sam).Get("/together/explore/spooning").AssertPropMissing("shared.0")

	// Clearing both marks forgets the row.
	client.WithoutRedirects().ActingAs(&alex).Put("/together/explore/spooning/marks", url.Values{"loved": {"false"}}).AssertFound()
	client.AssertDatabaseMissing("intimacy_marks", db.Values{"user_id": alex.ID, "slug": "spooning"})
}
