package feature_test

import (
	"crypto/ecdh"
	"crypto/rand"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/push"
	"app/tests"
)

func browser(t *testing.T, endpoint string) url.Values {
	t.Helper()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	return url.Values{"endpoint": {endpoint}, "p256dh": {encode(key.PublicKey().Bytes())}, "auth": {encode(make([]byte, 16))}}
}

func sentPrint(t *testing.T, client *laraveltest.Client, user *models.User) models.Print {
	t.Helper()
	print := upload(t, client, user)
	client.ActingAs(user).Post(path(print, "/submission"), submission(7)).AssertValid()

	return print
}

func pushed(title string) func(queuetest.Job[jobs.SendPush]) bool {
	return func(job queuetest.Job[jobs.SendPush]) bool { return job.Job.Message.Title == title }
}

func TestCustomersAndAdminsCommentOnAPrint(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	customer := client.Create(factories.User, func(user *models.User) { user.Name = "Ada" })
	stranger := client.Create(factories.User)
	draft := upload(t, client, &customer)
	print := sentPrint(t, client, &customer)
	say := func(text string) url.Values { return url.Values{"body": {text}} }

	client.ActingAs(&customer).Post(path(draft, "/comments"), say("too early")).AssertForbidden()
	client.ActingAs(&stranger).Post(path(print, "/comments"), say("hello")).AssertNotFound()
	client.ActingAs(&customer).Post(path(print, "/comments"), say("")).AssertInvalid("body")
	client.ActingAs(&customer).Post(path(print, "/comments"), say("In blue please"))
	client.ActingAs(&boss).Post(path(print, "/comments"), say("Sure"))

	client.ActingAs(&customer).Get(path(print, "")).
		AssertProp("comments.0.author", "Ada").AssertProp("comments.0.mine", true).AssertProp("comments.0.staff", false).
		AssertProp("comments.1.body", "Sure").AssertProp("comments.1.staff", true).
		AssertDontSee(boss.Email)
	client.ActingAs(&boss).Get("/").AssertProp("prints.0.comments_count", 2)

	first, err := model.Query[models.Comment]().OrderBy("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	own := "/comments/" + strconv.FormatInt(first.ID, 10)
	client.ActingAs(&boss).Delete(own).AssertNotFound()
	client.ActingAs(&customer).Delete(own)
	client.AssertDatabaseCount("comments", 1)
}

func TestTheRightPeopleGetPushNotifications(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	customer := client.Create(factories.User, func(user *models.User) { user.Name, user.Locale = "Ada", new("de") })
	client.ActingAs(&boss).Post("/push-subscriptions", browser(t, "https://fcm.googleapis.com/fcm/send/boss")).AssertValid()
	client.ActingAs(&customer).Post("/push-subscriptions", browser(t, "https://web.push.apple.com/ada")).AssertValid()

	queued := queuetest.New(client)
	print := sentPrint(t, client, &customer)
	queued.AssertPushedTimes[jobs.SendPush](1)
	queued.AssertPushed(pushed("New print to review"))
	client.ActingAs(&customer).Post(path(print, "/comments"), url.Values{"body": {"Hi"}})
	queued.AssertPushedTimes[jobs.SendPush](2)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool { return job.Job.Message.Body == "Ada: Hi" })
	client.ActingAs(&boss).Post(path(print, "/comments"), url.Values{"body": {"Hello"}})
	queued.AssertPushedTimes[jobs.SendPush](3)
	queued.AssertPushed(pushed("Neuer Kommentar zu Tetra"))

	move := func(status models.PrintStatus) {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {string(status)}, "price": {"20"}})
	}
	move(models.PrintAccepted)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return job.Job.Message.Title == "Dein Druck ist freigegeben" && job.Job.Message.Body == "Tetra · CHF 20.00"
	})
	move(models.PrintPrinting)
	queued.AssertPushedTimes[jobs.SendPush](4)
	move(models.PrintDone)
	queued.AssertPushed(pushed("Dein Druck ist abholbereit"))
	move(models.PrintCollected)
	queued.AssertPushedTimes[jobs.SendPush](5)
}

func TestPushSubscriptionsBelongToWhoeverIsLoggedIn(t *testing.T) {
	client := tests.New(t)
	first, second := client.Create(factories.User), client.Create(factories.User)
	const endpoint = "https://updates.push.services.mozilla.com/wpush/v2/shared"

	for _, bad := range []string{
		"http://fcm.googleapis.com/x", "https://192.168.1.10/x", "https://fcm.googleapis.com.evil.test/x",
		"https://fcm.googleapis.com:8080/x", "https://evilpush.apple.com/x",
	} {
		client.ActingAs(&first).Post("/push-subscriptions", browser(t, bad)).AssertInvalid("endpoint")
	}
	client.ActingAs(&first).Post("/push-subscriptions", browser(t, endpoint)).AssertValid()
	client.ActingAs(&second).Post("/push-subscriptions", browser(t, endpoint)).AssertValid()
	client.AssertDatabaseCount("push_subscriptions", 1)
	client.ActingAs(&first).DeleteJSON("/push-subscriptions", map[string]string{"endpoint": endpoint}).AssertValid()
	client.AssertDatabaseCount("push_subscriptions", 1)
	client.ActingAs(&second).Post("/logout", url.Values{"push_endpoint": {endpoint}})
	client.AssertDatabaseCount("push_subscriptions", 0)
}

func TestAPushSubscriptionThatIsGoneIsRemoved(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://prints.test"}))
	user := client.Create(factories.User)
	client.ActingAs(&user).Post("/push-subscriptions", browser(t, "https://fcm.googleapis.com/fcm/send/1")).AssertValid()
	subscription, err := model.Query[models.PushSubscription]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	job := jobs.SendPush{SubscriptionID: subscription.ID, Message: push.Message{Title: "Hi", Path: "/"}}

	fake := httpclienttest.New(client).Respond("fcm.googleapis.com/*", httpclienttest.NewSequence(
		httpclienttest.Status(201), httpclienttest.Status(410),
	))
	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.HasHeader("Content-Encoding", "aes128gcm") && req.HasHeader("Ttl", "259200")
	})
	client.AssertDatabaseCount("push_subscriptions", 1)

	if err := job.Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("push_subscriptions", 0)
}
