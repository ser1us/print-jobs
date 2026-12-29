package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestTheFirstVisitFollowsTheBrowser(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("locale", "en").AssertSee(`<html lang="en">`)
	client.WithHeader("Accept-Language", "fr-CH, de-CH;q=0.9, en;q=0.8").Get("/login").
		AssertProp("locale", "de").AssertSee(`<html lang="de">`)
}

func TestVisitorsSwitchLanguageBeforeLoggingIn(t *testing.T) {
	client := tests.New(t)

	client.Put("/locale", url.Values{"locale": {"fr"}}).AssertInvalid("locale")
	client.Put("/locale", url.Values{"locale": {"de"}}).AssertCookie("locale", "de")
	client.WithCookie("locale", "de").Get("/login").AssertProp("locale", "de")
	client.WithCookie("locale", "nope").Get("/login").AssertProp("locale", "en")
}

func TestTheAccountRemembersItsLanguage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Put("/locale", url.Values{"locale": {"de"}})
	client.Refresh(&user)
	client.ActingAs(&user).WithCookie("locale", "en").Get("/").AssertProp("locale", "de")

	client.ActingAs(&user).WithHeader("Accept", "application/json").Post("/prints", url.Values{"title": {""}}).
		AssertSee("Lade eine 3MF- oder STL-Datei hoch oder füge einen Link ein.")
}

func TestNotificationsAreInTheOwnersLanguage(t *testing.T) {
	client := tests.New(t, withWebhook)
	fakeSpoolman(client)
	queued := queuetest.New(client)
	boss := admin(client)
	customer := client.Create(factories.User, func(user *models.User) { user.Locale = new("en") })
	client.ActingAs(&boss).Put("/locale", url.Values{"locale": {"de"}})

	print := upload(t, client, &customer)
	client.ActingAs(&customer).Post(path(print, "/submission"), submission(7))
	queued.AssertPushed(func(job queuetest.Job[jobs.NotifyAdmin]) bool {
		return job.Job.Title == "Neuer Druck zu prüfen"
	})
}
