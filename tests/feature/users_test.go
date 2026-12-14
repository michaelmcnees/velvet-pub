package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestAdminsCanListAndAddPeople(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).Get("/users").AssertOK().AssertInertia("Users/Index").AssertProp("users.0.email", admin.Email)

	client.ActingAs(&admin).Post("/users", url.Values{
		"name":     {"Sam"},
		"email":    {"Sam@Example.com"},
		"role":     {"member"},
		"password": {"a long password"},
	}).AssertRedirectToRoute("users.index")

	client.AssertDatabaseHas("users", db.Values{"email": "sam@example.com", "role": "member"})
}

func TestNewPeopleNeedAValidRoleAndUniqueEmail(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)

	client.ActingAs(&admin).Post("/users", url.Values{
		"name":     {"Someone"},
		"email":    {admin.Email},
		"role":     {"owner"},
		"password": {"a long password"},
	}).AssertInvalid("email", "role")
}

func TestMembersCannotManagePeople(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&member).Get("/users").AssertForbidden()
	client.ActingAs(&member).Post("/users", url.Values{
		"name": {"Sneaky"}, "email": {"sneaky@example.com"}, "role": {"admin"}, "password": {"a long password"},
	}).AssertForbidden()
	client.ActingAs(&member).Delete("/users/" + strconv.FormatInt(other.ID, 10)).AssertForbidden()

	client.AssertDatabaseMissing("users", db.Values{"email": "sneaky@example.com"})
	client.AssertModelExists(&other)
}

func TestAdminsCanRemoveOthersButNotThemselves(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.Admin)
	member := client.Create(factories.User)

	client.ActingAs(&admin).Delete("/users/" + strconv.FormatInt(member.ID, 10)).AssertRedirectToRoute("users.index")
	client.AssertModelMissing(&member)

	client.ActingAs(&admin).Delete("/users/" + strconv.FormatInt(admin.ID, 10)).AssertForbidden()
	client.AssertModelExists(&admin)
}
