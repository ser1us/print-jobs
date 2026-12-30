package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsSetTheDeliveryFees(t *testing.T) {
	client := tests.New(t)
	boss, customer := admin(client), client.Create(factories.User)
	fee := url.Values{"zone": {"abroad"}, "kilograms": {"2.5"}, "price": {"19.5"}}

	client.ActingAs(&customer).Get("/delivery-fees").AssertNotFound()
	client.ActingAs(&customer).Post("/delivery-fees", fee).AssertNotFound()
	client.ActingAs(&boss).Get("/delivery-fees").AssertInertia("DeliveryFees").
		AssertProp("fees.0.max_grams", 2000).AssertProp("fees.0.rappen", 900)
	client.ActingAs(&boss).Post("/delivery-fees", fee).AssertValid()
	client.ActingAs(&boss).Post("/delivery-fees", fee).AssertInvalid("kilograms")
	client.ActingAs(&boss).Post("/delivery-fees", url.Values{"zone": {"moon"}}).AssertInvalid("zone", "kilograms", "price")
	client.ActingAs(&boss).Put("/delivery-fees/4", url.Values{"zone": {"abroad"}, "kilograms": {"2.5"}, "price": {"0"}}).AssertValid()
	client.ActingAs(&boss).Get("/delivery-fees").
		AssertProp("fees.1.zone", "abroad").AssertProp("fees.1.max_grams", 2500).AssertProp("fees.1.rappen", 0)
	client.ActingAs(&boss).Delete("/delivery-fees/4")
	client.AssertDatabaseCount("delivery_fees", 3)
}

func TestDeliveryIsPartOfThePriceOfPrintsThatAreSent(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := upload(t, client, &customer)
	client.ActingAs(&customer).Post(path(print, "/submission"), submission(7))
	priced := url.Values{"status": {"accepted"}, "price": {"15.05"}, "delivery": {"9"}}

	client.ActingAs(&boss).Put(path(print, "/status"), priced).AssertValid()
	client.Refresh(&print)
	if *print.PriceRappen != 1505 || print.DeliveryRappen != nil {
		t.Errorf("picked up: price = %d, delivery = %v", *print.PriceRappen, print.DeliveryRappen)
	}

	print.DeliveryAddress = &db.JSON[models.PrintAddress]{V: models.PrintAddress{Name: "Ada", Zip: "8001", City: "Zürich", Country: "CH"}}
	if err := model.Save(client.Context(), &print); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"accepted"}, "price": {"15.05"}, "delivery": {"-1"}}).AssertInvalid("delivery")
	for _, page := range []string{"/status", "/review"} {
		client.ActingAs(&boss).Put(path(print, page), priced).AssertValid()
		client.ActingAs(&customer).Get(path(print, "")).
			AssertProp("print.price_rappen", 2405).AssertProp("print.delivery_rappen", 900)
	}
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"printing"}}).AssertValid()
	client.Refresh(&print)
	if *print.PriceRappen != 2405 || *print.DeliveryRappen != 900 {
		t.Errorf("moving it changed the price to %d with delivery %d", *print.PriceRappen, *print.DeliveryRappen)
	}

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"collected"}, "tracking_code": {"<b>"}}).AssertInvalid("tracking_code")
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"collected"}, "tracking_code": {"99.00.123456.12345678"}}).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).AssertProp("print.tracking_code", "990012345612345678")
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"done"}}).AssertValid()
	client.ActingAs(&boss).Get(path(print, "")).AssertProp("print.tracking_code", "990012345612345678")
	client.ActingAs(&boss).Put(path(print, "/review"), priced).AssertValid()
	client.ActingAs(&boss).Get(path(print, "")).AssertProp("print.tracking_code", nil)
}
