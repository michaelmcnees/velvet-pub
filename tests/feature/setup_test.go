package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestLoginSendsAFreshInstallToSetup(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertRedirectToRoute("setup")
}

func TestTheFirstPersonBecomesAnAdmin(t *testing.T) {
	client := tests.New(t)

	client.Get("/setup").AssertOK().AssertInertia("Setup/Create")

	client.Post("/setup", url.Values{
		"name":                  {"Alex"},
		"email":                 {"Alex@Example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertRedirectToRoute("home").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "alex@example.com", "role": "admin"})
}

func TestSetupRequiresAConfirmedPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/setup", url.Values{
		"name":                  {"Alex"},
		"email":                 {"alex@example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"wrong horse"},
	}).AssertInvalid("password")

	client.AssertDatabaseCount("users", 0)
}

func TestSetupClosesOnceSomeoneExists(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Admin)

	client.Get("/setup").AssertNotFound()
	client.Post("/setup", url.Values{
		"name":                  {"Intruder"},
		"email":                 {"intruder@example.com"},
		"password":              {"correct horse"},
		"password_confirmation": {"correct horse"},
	}).AssertNotFound()

	client.AssertDatabaseMissing("users", db.Values{"email": "intruder@example.com"})
}
