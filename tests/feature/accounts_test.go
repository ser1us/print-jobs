package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/links"
	"app/models"
	"app/tests"
)

func signUp(email string) url.Values {
	return url.Values{"name": {"Ada"}, "email": {email}, "password": {"correct horse"}, "password_confirmation": {"correct horse"}}
}

func findUser(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()
	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return user
}

func passwordLink(t *testing.T, client *laraveltest.Client, user *models.User) string {
	t.Helper()
	link, err := links.Password(client.Context(), user)
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func TestSigningUpAndLoggingIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{"name": {"Ada"}, "email": {"ada@example.com"}, "password": {"short"}}).AssertInvalid("password")
	client.Post("/register", signUp("Ada@Example.com")).AssertRedirect("/")
	client.Get("/").AssertRedirect("/waiting")
	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "access": models.AccessPending, "email_verified_at": nil})

	client.Post("/logout", nil)
	client.Post("/register", signUp("ada@example.com")).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {"ada@example.com"}, "password": {"wrong password"}}).AssertInvalid("email")
	client.Get("/").AssertRedirect("/login")
	client.Post("/login", url.Values{"email": {"ADA@example.com"}, "password": {"correct horse"}}).AssertRedirect("/")
	client.Get("/").AssertRedirect("/waiting")
}

func TestOnlyInvitedPeopleCanSignUpWhenItIsInviteOnly(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"INVITE_ONLY": "true"}))

	client.Get("/login").AssertProp("inviteOnly", true)
	client.Get("/register").AssertRedirect("/login")
	client.Post("/register", signUp("ada@example.com")).AssertForbidden()
	client.AssertDatabaseCount("users", 0)

	invite := models.Invite{Email: "ada@example.com"}
	if err := model.Create(client.Context(), &invite); err != nil {
		t.Fatal(err)
	}
	link, err := links.Invite(client.Context(), &invite)
	if err != nil {
		t.Fatal(err)
	}
	client.Post(link, signUp("ada@example.com")).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "access": models.AccessApproved})
}

func TestNobodyCanSignUpAsTheOwner(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", signUp("Boss@Example.com")).AssertInvalid("email")
	client.AssertDatabaseCount("users", 0)
}

func TestAnUnverifiedAccountWithAnOwnersAddressIsNotTheOwner(t *testing.T) {
	client := tests.New(t)
	squatter := client.Create(factories.User.State(factories.Unverified), func(user *models.User) { user.Email = "boss@example.com" })
	client.ActingAs(&squatter).Get("/people").AssertNotFound()

	client.Command("owner:link").AssertSuccessful().AssertOutputContains("/passwords/")
	client.Refresh(&squatter)
	if squatter.Password != nil || squatter.EmailVerifiedAt == nil {
		t.Fatal("the squatter's password still works")
	}
}

func TestTheOwnerSetsAPasswordThroughAOneTimeLink(t *testing.T) {
	client := tests.New(t)
	client.Command("owner:link").AssertSuccessful().AssertOutputContains("boss@example.com")
	owner := findUser(t, client, "boss@example.com")
	link := passwordLink(t, client, &owner)

	client.Get(link + "x").AssertForbidden()
	client.Get(link).AssertInertia("Password").AssertProp("email", "boss@example.com")
	password := url.Values{"password": {"correct horse"}, "password_confirmation": {"correct horse"}}
	client.Post(link, password).AssertRedirect("/")
	client.Get("/people").AssertOK()

	client.Get(link).AssertForbidden()
	client.Post(link, password).AssertForbidden()
	client.Command("owner:link").AssertSuccessful().AssertOutputMissing("/passwords/")
	client.Command("owner:link --reset").AssertSuccessful().AssertOutputContains("/passwords/")
}

func TestInvitedPeopleGetStraightIn(t *testing.T) {
	client := tests.New(t)
	boss := admin(client)
	client.ActingAs(&boss).Post("/invites", url.Values{"email": {boss.Email}}).AssertInvalid("email")
	client.ActingAs(&boss).Post("/invites", url.Values{"email": {"Ada@Example.com"}})
	invite, err := model.Query[models.Invite]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	link, err := links.Invite(client.Context(), &invite)
	if err != nil {
		t.Fatal(err)
	}

	guest := client.NewBrowser()
	guest.Get(fmt.Sprintf("/invitations/%d/%s", invite.ID, links.InviteStamp(&invite))).AssertForbidden()
	guest.Get(link).AssertInertia("Register").AssertProp("email", "ada@example.com")
	guest.Post(link, signUp("someone@else.com")).AssertRedirect("/")
	guest.Get("/").AssertOK().AssertInertia("Prints/Index")
	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com", "access": models.AccessApproved})
	client.AssertDatabaseCount("invites", 0)
}

func TestAdminsHelpWithForgottenPasswords(t *testing.T) {
	client := tests.New(t)
	owner, person := admin(client), client.Create(factories.User)
	helper := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	other := client.Create(factories.User, func(user *models.User) { user.IsAdmin = true })
	reset := func(user models.User) string { return fmt.Sprintf("/people/%d/password-link", user.ID) }

	client.ActingAs(&person).Post(reset(person), nil).AssertNotFound()
	client.ActingAs(&helper).Post(reset(person), nil).AssertRedirect("/")
	client.ActingAs(&helper).Post(reset(owner), nil).AssertNotFound()
	client.ActingAs(&helper).Post(reset(other), nil).AssertNotFound()
	client.ActingAs(&owner).Post(reset(helper), nil).AssertRedirect("/")
}

func TestChangingYourOwnPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	link := passwordLink(t, client, &user)
	client.Post(link, url.Values{"password": {"correct horse"}, "password_confirmation": {"correct horse"}})

	change := url.Values{"current_password": {"nope"}, "password": {"battery staple"}, "password_confirmation": {"battery staple"}}
	client.Put("/account/password", change).AssertInvalid("current_password")
	change.Set("current_password", "correct horse")
	client.Put("/account/password", change)
	client.Put("/account", url.Values{"name": {"Grace"}})
	client.Post("/logout", nil)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"battery staple"}}).AssertRedirect("/")
	client.AssertDatabaseHas("users", db.Values{"email": user.Email, "name": "Grace"})
}
