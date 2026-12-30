package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPrintsStayOnTheBoardUntilTheirPaymentIsConfirmed(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := sentPrint(t, client, &customer)
	payment := path(print, "/payment")

	client.ActingAs(&boss).Put(payment, nil).AssertInvalid("price")
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"collected"}, "price": {"20"}}).AssertValid()
	client.ActingAs(&customer).Put(payment, nil).AssertNotFound()
	client.ActingAs(&boss).Get("/").
		AssertProp("prints.0.id", print.ID).AssertProp("prints.0.paid_at", nil).AssertProp("paid.rappen", 0)

	client.ActingAs(&boss).Put(payment, nil).AssertValid()
	client.ActingAs(&boss).Get("/").AssertProp("paid.rappen", 2000).AssertProp("prints.0.id", print.ID).AssertPropMissing("debts.0")

	client.ActingAs(&boss).Delete(payment)
	client.ActingAs(&boss).Get("/").AssertProp("paid.rappen", 0).AssertProp("debts.0.rappen", 2000)
}

func TestPaidPrintsAreGroupedByYear(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	thisYear := time.Now().Year()
	prints := []models.Print{sentPrint(t, client, &customer), sentPrint(t, client, &customer)}
	for i, paid := range []time.Time{time.Now(), time.Date(thisYear-2, 6, 1, 12, 0, 0, 0, time.UTC)} {
		client.Refresh(&prints[i])
		prints[i].Status, prints[i].PriceRappen, prints[i].PaidAt = models.PrintCollected, new(int64(1000*(i+1))), &paid
		if err := model.Save(client.Context(), &prints[i]); err != nil {
			t.Fatal(err)
		}
	}

	client.ActingAs(&boss).Get("/").AssertProp("paid.year", thisYear).AssertProp("paid.years", []int{thisYear, thisYear - 2}).
		AssertProp("prints.0.id", prints[0].ID).AssertPropMissing("prints.1").AssertProp("paid.rappen", 1000)
	old := time.Date(thisYear-2, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006")
	client.ActingAs(&boss).Get("/?year="+old).AssertProp("prints.0.id", prints[1].ID).AssertPropMissing("prints.1").AssertProp("paid.rappen", 2000)
	client.ActingAs(&boss).Get("/?year=1999").AssertProp("paid.year", thisYear)
}
