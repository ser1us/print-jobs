package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestNotificationsAreOfferedUntilSomeoneDeclines(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)

	client.ActingAs(&boss).Get("/").AssertProp("push.declined", false)
	client.ActingAs(&customer).Get("/").AssertProp("push.declined", false)
	client.ActingAs(&customer).Delete("/push-offer").AssertValid()
	client.Refresh(&customer)
	client.ActingAs(&customer).Get("/").AssertProp("push.declined", true)
	client.ActingAs(&boss).Get("/").AssertProp("push.declined", false)
}

func TestTurningNotificationsOffDeclinesThem(t *testing.T) {
	client := tests.New(t)
	customer := client.Create(factories.User)
	const endpoint = "https://fcm.googleapis.com/fcm/send/ada"

	client.ActingAs(&customer).Post("/push-subscriptions", browser(t, endpoint)).AssertValid()
	client.ActingAs(&customer).Get("/").AssertProp("push.declined", false).AssertProp("push.endpoints.0", endpoint)
	client.ActingAs(&customer).DeleteJSON("/push-subscriptions", map[string]string{"endpoint": endpoint}).AssertValid()
	client.Refresh(&customer)
	client.ActingAs(&customer).Get("/").AssertProp("push.declined", true)
}
