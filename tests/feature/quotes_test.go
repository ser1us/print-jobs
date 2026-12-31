package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

func quoteRequest(t *testing.T, client *laraveltest.Client, customer *models.User) models.Print {
	t.Helper()
	print := upload(t, client, customer)
	form := submission(7)
	form.Set("quote_requested", "true")
	client.ActingAs(customer).Post(path(print, "/submission"), form).AssertValid()

	return print
}

func assertStatus(t *testing.T, client *laraveltest.Client, print *models.Print, status models.PrintStatus) {
	t.Helper()
	client.Refresh(print)
	if print.Status != status {
		t.Errorf("status = %s, want %s", print.Status, status)
	}
}

func TestCustomersAcceptAQuoteBeforeAnythingIsPrinted(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer, stranger := admin(client), client.Create(factories.User), client.Create(factories.User)
	print := quoteRequest(t, client, &customer)
	client.ActingAs(&customer).Post("/push-subscriptions", browser(t, "https://fcm.googleapis.com/fcm/send/ada")).AssertValid()
	yes := url.Values{"accepted": {"true"}, "price_rappen": {"1000"}}
	client.ActingAs(&customer).Put(path(print, "/quote"), yes).AssertForbidden()

	queued := queuetest.New(client)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"10"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintQuoted)
	queued.AssertPushed(func(job queuetest.Job[jobs.SendPush]) bool {
		return job.Job.Message.Title == "Your quote is ready" && job.Job.Message.Body == "Tetra · CHF 10.00"
	})

	client.ActingAs(&customer).Get(path(print, "")).AssertPropMissing("bankAccount").AssertPropMissing("ahead")
	client.ActingAs(&boss).Put(path(print, "/payment"), nil).AssertInvalid("price")
	client.ActingAs(&stranger).Put(path(print, "/quote"), yes).AssertNotFound()
	client.ActingAs(&boss).Put(path(print, "/quote"), yes).AssertNotFound()
	client.ActingAs(&customer).Put(path(print, "/quote"), url.Values{"accepted": {"true"}, "price_rappen": {"900"}}).AssertInvalid("price_rappen")
	client.ActingAs(&customer).Put(path(print, "/quote"), url.Values{}).AssertInvalid("accepted", "price_rappen")

	client.ActingAs(&customer).Put(path(print, "/quote"), yes).AssertRedirect(path(print, ""))
	assertStatus(t, client, &print, models.PrintAccepted)
	client.ActingAs(&customer).Get(path(print, "")).AssertProp("print.quote_accepted_rappen", 1000).AssertProp("ahead", 0)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"printing"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintPrinting)
}

func TestAHigherPriceNeedsANewAnswer(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := quoteRequest(t, client, &customer)
	review := func(price string) url.Values { return url.Values{"status": {"accepted"}, "price": {price}} }
	client.ActingAs(&boss).Put(path(print, "/review"), review("10")).AssertValid()
	client.ActingAs(&customer).Put(path(print, "/quote"), url.Values{"accepted": {"true"}, "price_rappen": {"1000"}}).AssertValid()

	client.ActingAs(&boss).Put(path(print, "/review"), review("8")).AssertValid()
	assertStatus(t, client, &print, models.PrintAccepted)
	paid := review("12")
	paid.Set("paid", "true")
	client.ActingAs(&boss).Put(path(print, "/review"), paid).AssertInvalid("paid")
	client.ActingAs(&boss).Put(path(print, "/review"), review("12")).AssertValid()
	assertStatus(t, client, &print, models.PrintQuoted)
}

func TestCustomersTurnDownAQuote(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := quoteRequest(t, client, &customer)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"10"}}).AssertValid()

	client.ActingAs(&customer).Put(path(print, "/quote"), url.Values{"accepted": {"false"}, "price_rappen": {"1000"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintDeclined)
	if !print.QuoteDeclined {
		t.Error("the print should say that the customer turned it down")
	}

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"5"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintQuoted)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintAccepted)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"printing"}}).AssertValid()
	assertStatus(t, client, &print, models.PrintPrinting)
}

func TestCustomersSayWhenTheyNeedAPrint(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	client.TravelTo(time.Date(2027, 1, 10, 12, 0, 0, 0, time.UTC))
	customer := client.Create(factories.User)
	print := upload(t, client, &customer)
	form := submission(7)

	form.Set("needed_by", "2027-01-09")
	client.ActingAs(&customer).Post(path(print, "/submission"), form).AssertInvalid("needed_by")
	form.Set("needed_by", "2027-01-10")
	client.ActingAs(&customer).Post(path(print, "/submission"), form).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).AssertProp("print.needed_by", "2027-01-10")
}

func TestCustomersAreAskedAgainAfterANo(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	move := func(print models.Print, status, price string) {
		client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {status}, "price": {price}}).AssertValid()
	}
	answer := func(print models.Print, accepted, rappen string) {
		client.ActingAs(&customer).Put(path(print, "/quote"), url.Values{"accepted": {accepted}, "price_rappen": {rappen}}).AssertValid()
	}

	raised := quoteRequest(t, client, &customer)
	move(raised, "accepted", "10")
	answer(raised, "true", "1000")
	move(raised, "accepted", "12")
	answer(raised, "false", "1200")
	move(raised, "accepted", "10")
	assertStatus(t, client, &raised, models.PrintQuoted)

	unasked := sentPrint(t, client, &customer)
	move(unasked, "quoted", "10")
	answer(unasked, "false", "1000")
	client.ActingAs(&boss).Put(path(unasked, "/status"), url.Values{"status": {"submitted"}}).AssertValid()
	move(unasked, "accepted", "9")
	assertStatus(t, client, &unasked, models.PrintQuoted)
}

func TestPaidPrintsAreNotQuotedAgain(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := sentPrint(t, client, &customer)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"10"}}).AssertValid()
	client.ActingAs(&boss).Put(path(print, "/payment"), nil).AssertValid()
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"quoted"}}).AssertInvalid("price")
	assertStatus(t, client, &print, models.PrintAccepted)
}
