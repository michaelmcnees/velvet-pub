package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

func TestADiaryPinHidesTheDiaryUntilEntered(t *testing.T) {
	c := newCatalogue(t)
	client := c.client.WithoutRedirects()
	me := &c.user

	client.ActingAs(me).Post("/together/diary", url.Values{
		"happened_on": {"2026-12-12"}, "title": {"Just us"}, "body": {"Candles."}, "private": {"true"},
	}).AssertFound()
	entry, err := model.Query[models.DiaryEntry]().First(c.client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/together/diary/" + strconv.FormatInt(entry.ID, 10)

	hashed, err := hash.Make(c.client.Context(), "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	me.Password = hashed
	if err := model.Save(c.client.Context(), me); err != nil {
		t.Fatal(err)
	}

	// Without a PIN, nothing changes.
	client.ActingAs(me).Get(path).AssertOK()
	client.ActingAs(me).Put("/together/diary/pin", url.Values{"pin": {"12ab"}, "pin_confirmation": {"12ab"}}).AssertInvalid("pin")
	client.ActingAs(me).Put("/together/diary/pin", url.Values{"pin": {"2468"}, "pin_confirmation": {"2468"}}).AssertFound()
	reload := func() {
		fresh, err := model.Find[models.User](c.client.Context(), me.ID)
		if err != nil {
			t.Fatal(err)
		}
		*me = fresh
	}
	reload()
	if me.DiaryPin == nil || *me.DiaryPin == "2468" {
		t.Fatalf("pin stored as %v", me.DiaryPin)
	}

	// Setting the PIN leaves the diary open; locking it closes it everywhere.
	client.ActingAs(me).Get(path).AssertOK()
	client.ActingAs(me).Post("/together/diary/lock", nil).AssertFound()
	client.ActingAs(me).Get(path).AssertRedirect("/together/diary/unlock?next=" + url.QueryEscape(path))
	client.ActingAs(me).Post("/together/diary", url.Values{"happened_on": {"2026-12-13"}, "body": {"x"}}).
		AssertRedirect("/together/diary/unlock?next=%2Ftogether%2Fdiary")
	client.ActingAs(me).Get("/together").AssertProp("diaryLocked", true).AssertPropMissing("recent.0")

	client.ActingAs(me).Post("/together/diary/unlock", url.Values{"pin": {"0000"}, "next": {path}}).AssertInvalid("pin")
	client.ActingAs(me).Post("/together/diary/unlock", url.Values{"pin": {"2468"}, "next": {"https://evil.example"}}).
		AssertRedirect("/together/diary")
	client.ActingAs(me).Get(path).AssertOK()
	client.ActingAs(me).Get("/together").AssertProp("diaryLocked", false).AssertProp("recent.0.id", entry.ID)

	// It locks itself after a while away.
	c.client.Travel(11 * time.Minute)
	client.ActingAs(me).Get(path).AssertRedirect("/together/diary/unlock?next=" + url.QueryEscape(path))
	c.client.TravelBack()

	// Guessing is paused after five wrong tries, even for the right PIN.
	for range 5 {
		client.ActingAs(me).Post("/together/diary/unlock", url.Values{"pin": {"1111"}}).AssertInvalid("pin")
	}
	client.ActingAs(me).Post("/together/diary/unlock", url.Values{"pin": {"2468"}}).AssertInvalid("pin")
	client.ActingAs(me).DeleteJSON("/together/diary/pin", map[string]string{"password": "wrong"}).AssertInvalid("password")
	c.client.Travel(6 * time.Minute)
	client.ActingAs(me).DeleteJSON("/together/diary/pin", map[string]string{"password": "correct horse"}).AssertFound()
	c.client.TravelBack()
	reload()
	client.ActingAs(me).Get(path).AssertOK()

	// A partner's own diary view isn't locked by someone else's PIN.
	partner := c.client.Create(factories.User)
	client.ActingAs(&partner).Get("/together/diary").AssertOK()
}
