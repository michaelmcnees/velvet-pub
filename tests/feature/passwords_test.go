package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

func TestPeopleCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/account/password").AssertOK().AssertInertia("Account/Password")

	client.ActingAs(&user).Put("/account/password", url.Values{
		"current_password":      {"password"},
		"password":              {"a new long password"},
		"password_confirmation": {"a new long password"},
	}).AssertRedirect("/account/password")

	if err := model.Refresh(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	if ok := hash.Check("a new long password", user.Password); !ok {
		t.Fatal("expected the new password to be stored")
	}
}

func TestChangingAPasswordNeedsTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/account/password", url.Values{
		"current_password":      {"not it"},
		"password":              {"a new long password"},
		"password_confirmation": {"a new long password"},
	}).AssertInvalid("current_password")
}
