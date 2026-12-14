package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Admin)

	client.Get("/").AssertRedirectToRoute("login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestPeopleCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("home").
		AssertAuthenticatedAs(&user)

	client.Get("/").AssertOK().AssertInertia("Dashboard").AssertProp("auth.user.email", user.Email)

	client.Post("/logout", url.Values{}).AssertRedirectToRoute("login").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"nope"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"nope"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}

func TestThePasswordHashNeverReachesThePage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertPropMissing("auth.user.password")
}
