package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestAdminsSetUpThePrinters(t *testing.T) {
	client := tests.New(t)
	boss, customer := admin(client), client.Create(factories.User)
	form := url.Values{"name": {"Big one"}, "width": {"300.5"}, "depth": {"300"}, "height": {"400"}, "colors": {"5"}}

	client.ActingAs(&customer).Get("/printers").AssertNotFound()
	client.ActingAs(&customer).Post("/printers", form).AssertNotFound()
	client.ActingAs(&boss).Post("/printers", url.Values{"name": {"Broken"}, "width": {"0"}}).AssertInvalid("width", "colors")
	client.ActingAs(&boss).Post("/printers", form).AssertValid()
	client.ActingAs(&boss).Get("/printers").AssertInertia("Printers").
		AssertProp("printers.0.width", 300.5).AssertProp("printers.0.colors", 5)
}

func TestPrintsCanBeSentWithoutAnyPrinter(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	customer := client.Create(factories.User)

	print := sentPrint(t, client, &customer)
	client.Refresh(&print)
	if print.Status != models.PrintSubmitted || print.PrinterID != nil {
		t.Errorf("unexpected print %+v", print)
	}
}

func TestCustomersSeeHowManyPrintsComeFirst(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, first, second := admin(client), client.Create(factories.User), client.Create(factories.User)
	a, b := sentPrint(t, client, &first), sentPrint(t, client, &second)
	c := sentPrint(t, client, &first)
	id := func(print models.Print) string { return strconv.FormatInt(print.ID, 10) }

	client.ActingAs(&first).Get("/").AssertProp("ahead."+id(a), 0).AssertProp("ahead."+id(c), 2).AssertPropMissing("ahead." + id(b))
	client.ActingAs(&second).Get(path(b, "")).AssertProp("ahead", 1)

	client.ActingAs(&boss).Put(path(c, "/status"), url.Values{"status": {"printing"}, "price": {"5"}})
	client.ActingAs(&first).Get("/").AssertProp("ahead."+id(a), 1).AssertPropMissing("ahead." + id(c))
	client.ActingAs(&boss).Put(path(a, "/status"), url.Values{"status": {"declined"}})
	client.ActingAs(&second).Get(path(b, "")).AssertProp("ahead", 1)
}

func TestUnreadCommentsAreListedUntilTheyAreRead(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer, stranger := admin(client), client.Create(factories.User), client.Create(factories.User)
	print, other := sentPrint(t, client, &customer), sentPrint(t, client, &customer)
	for _, target := range []models.Print{print, print, other} {
		client.ActingAs(&customer).Post(path(target, "/comments"), url.Values{"body": {"Hi"}})
	}

	client.ActingAs(&customer).Get("/").AssertProp("auth.unread", 0)
	client.ActingAs(&stranger).Get("/").AssertProp("auth.unread", 0)
	client.ActingAs(&boss).Get("/").AssertProp("auth.unread", 3).AssertProp("unread.0.print_id", other.ID)

	client.ActingAs(&stranger).Post(path(print, "/reads"), url.Values{"comment_id": {"2"}}).AssertNotFound()
	client.ActingAs(&boss).Post(path(print, "/reads"), url.Values{"comment_id": {"1"}})
	client.ActingAs(&boss).Get("/").AssertProp("auth.unread", 2)
	client.ActingAs(&boss).Delete("/unread-comments")
	client.ActingAs(&boss).Get("/").AssertProp("auth.unread", 0)

	client.ActingAs(&boss).Post(path(print, "/comments"), url.Values{"body": {"Hello"}})
	client.ActingAs(&customer).Get("/").AssertProp("auth.unread", 1)
}

func TestAdminsRemindCustomersOfOpenPayments(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	customer := client.Create(factories.User, func(user *models.User) { user.Name, user.Locale = "Ada", new("de") })
	finished, printing := sentPrint(t, client, &customer), sentPrint(t, client, &customer)
	again := sentPrint(t, client, &customer)
	move := func(print models.Print, status, price string) {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {status}, "price": {price}}).AssertValid()
	}
	move(finished, "done", "20")
	move(again, "collected", "12.5")
	move(printing, "printing", "99")
	reminder := "/people/" + strconv.FormatInt(customer.ID, 10) + "/payment-reminder"

	client.ActingAs(&boss).Get("/").
		AssertProp("debts.0.rappen", 3250).AssertProp("debts.0.notifiable", false).AssertPropMissing("debts.1").
		AssertProp("debts.0.message", "Hallo Ada, für Tetra, Tetra sind noch CHF 32.50 offen. Du kannst hier bezahlen: http://example.com/")
	client.ActingAs(&boss).Post(reminder, nil).AssertInvalid("reminder")

	client.ActingAs(&customer).Post("/push-subscriptions", browser(t, "https://fcm.googleapis.com/fcm/send/ada")).AssertValid()
	queued := queuetest.New(client)
	client.ActingAs(&customer).Post(reminder, nil).AssertNotFound()
	client.ActingAs(&boss).Post(reminder, nil).AssertValid()
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return job.Job.Message.Title == "Eine Zahlung ist noch offen" && job.Job.Message.Body == "CHF 32.50 · Tetra, Tetra"
	})
	client.Refresh(&finished)
	client.Refresh(&printing)
	if finished.PaymentRemindedAt == nil || printing.PaymentRemindedAt != nil {
		t.Error("only finished prints should be marked as reminded")
	}
}
