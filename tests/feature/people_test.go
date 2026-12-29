package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNewPeopleWaitForApproval(t *testing.T) {
	client := tests.New(t)
	person, boss := client.Create(factories.User.State(factories.Pending)), admin(client)
	page := fmt.Sprintf("/people/%d", person.ID)

	client.ActingAs(&person).Get("/prints/create").AssertRedirect("/waiting")
	client.ActingAs(&person).Upload("/prints", nil, modelFile(t)).AssertRedirect("/waiting")
	client.AssertDatabaseCount("prints", 0)
	client.ActingAs(&person).Put(page, url.Values{"access": {"approved"}}).AssertNotFound()
	client.ActingAs(&person).Get("/people").AssertNotFound()

	client.ActingAs(&boss).Get("/people").AssertOK().AssertProp("auth.pending", 1)
	client.ActingAs(&boss).Put(page, url.Values{"access": {"approved"}})
	client.Refresh(&person)
	client.ActingAs(&person).Get("/prints/create").AssertOK()

	client.ActingAs(&boss).Put(page, url.Values{"access": {"blocked"}})
	client.Refresh(&person)
	client.ActingAs(&person).Get("/").AssertRedirect("/waiting")
	client.ActingAs(&person).Get("/waiting").AssertOK().AssertProp("blocked", true)
}

func TestAdminsCantBeBlocked(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)

	client.ActingAs(&boss).Put(fmt.Sprintf("/people/%d", boss.ID), url.Values{"access": {"blocked"}}).AssertInvalid("access")
}

func TestInvitedPeopleGetStraightIn(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client.ActingAs(&boss).Post("/invites", url.Values{"email": {"Ada@Example.com"}})
	google := client.FakeSocial(social.Google, &social.Profile{ID: "g-1", Name: "Ada", Email: "ada@example.com", EmailVerified: true})
	google.Get("/auth/google/callback").AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "access": models.AccessApproved})
	client.AssertDatabaseCount("invites", 0)
}

func TestTheOwnerChoosesOtherAdmins(t *testing.T) {
	client := tests.New(t)
	owner, helper, other := admin(client), client.Create(factories.User), client.Create(factories.User)
	waiting := client.Create(factories.User.State(factories.Pending))
	role := func(user models.User) string { return fmt.Sprintf("/people/%d/admin", user.ID) }

	client.ActingAs(&helper).Put(role(helper), nil).AssertNotFound()
	client.ActingAs(&owner).Put(role(waiting), nil).AssertInvalid("admin")
	client.ActingAs(&owner).Put(role(helper), nil)
	client.Refresh(&helper)
	client.ActingAs(&helper).Get("/").AssertInertia("Prints/Board")
	client.ActingAs(&helper).Get("/people").AssertOK().AssertProp("canChooseAdmins", false)

	client.ActingAs(&helper).Put(role(other), nil).AssertNotFound()
	client.ActingAs(&helper).Delete(role(owner)).AssertNotFound()
	client.ActingAs(&helper).Put(fmt.Sprintf("/people/%d", owner.ID), url.Values{"access": {"blocked"}}).AssertInvalid("access")

	client.ActingAs(&owner).Delete(role(helper))
	client.Refresh(&helper)
	client.ActingAs(&helper).Get("/").AssertInertia("Prints/Index")
	client.ActingAs(&helper).Get("/people").AssertNotFound()
}
