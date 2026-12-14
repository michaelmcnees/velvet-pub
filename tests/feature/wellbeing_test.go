package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestSelfChecksArePrivateAndRemindWhenDue(t *testing.T) {
	client, _ := newMediaClient(t)
	alex := client.Create(factories.User)
	sam := client.Create(factories.User)

	client.ActingAs(&alex).Get("/together/wellbeing").AssertOK().AssertInertia("Wellbeing/Index").
		AssertProp("checks.0.kind", "breast").AssertProp("checks.1.kind", "testicular").
		AssertProp("checks.1.due", false)
	client.ActingAs(&alex).Get("/together/wellbeing/elbow").AssertNotFound()

	// A reminder with no check yet makes it due, on the guide and on Home.
	client.WithoutRedirects().ActingAs(&alex).Put("/together/wellbeing/testicular/reminder", url.Values{"remind": {"true"}}).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Put("/together/wellbeing/testicular/reminder", url.Values{"remind": {"true"}}).AssertFound()
	client.AssertDatabaseCount("self_check_reminders", 1)
	client.ActingAs(&alex).Get("/").AssertOK().AssertInertia("Dashboard").
		AssertProp("checks.1.remind", true).AssertProp("checks.1.due", true).AssertProp("checks.0.due", false)

	today := date.Now(client.Context()).Format(time.DateOnly)
	client.WithoutRedirects().ActingAs(&alex).Post("/together/wellbeing/testicular/checks", url.Values{"checked_on": {today}, "note": {"  all normal "}}).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Post("/together/wellbeing/testicular/checks", url.Values{"checked_on": {"yesterday"}}).AssertInvalid("checked_on")
	client.AssertDatabaseHas("self_checks", db.Values{"user_id": alex.ID, "kind": "testicular", "note": "all normal"})
	client.ActingAs(&alex).Get("/together/wellbeing/testicular").AssertOK().AssertInertia("Wellbeing/Show").
		AssertProp("status.due", false).AssertProp("history.0.note", "all normal")

	// Sam never sees Alex's checks or reminders, and can't remove them.
	client.ActingAs(&sam).Get("/together/wellbeing/testicular").AssertProp("status.remind", false).
		AssertProp("status.last_checked", nil).AssertPropMissing("history.0")
	check, err := model.Query[models.SelfCheck]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.WithoutRedirects().ActingAs(&sam).Delete("/together/wellbeing/checks/" + fmtInt(check.ID)).AssertNotFound()

	// A month later it's due again.
	if _, err := db.Exec(client.Context(), "update self_checks set checked_on = checked_on - interval '30 days'"); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&alex).Get("/together/wellbeing").AssertProp("checks.1.due", true)

	client.WithoutRedirects().ActingAs(&alex).Delete("/together/wellbeing/checks/" + fmtInt(check.ID)).AssertFound()
	client.WithoutRedirects().ActingAs(&alex).Put("/together/wellbeing/testicular/reminder", url.Values{"remind": {"false"}}).AssertFound()
	client.AssertDatabaseCount("self_checks", 0)
	client.AssertDatabaseCount("self_check_reminders", 0)
}
