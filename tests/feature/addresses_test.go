package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func addressForm(street string, kinds ...string) url.Values {
	return url.Values{
		"name": {"Ada"}, "street": {street}, "house_number": {"1a"}, "zip": {"8000"}, "city": {"Zürich"}, "country": {"CH"},
		"kinds[]": kinds,
	}
}

func findAddress(t *testing.T, client *laraveltest.Client, street string, kind models.AddressKind) models.Address {
	t.Helper()
	address, err := model.Query[models.Address]().WhereEq("street", street).WhereEq("kind", kind).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return address
}

func TestPeopleKeepSeveralAddressesOfEachKind(t *testing.T) {
	client := tests.New(t)
	user, other := client.Create(factories.User), client.Create(factories.User)

	client.ActingAs(&user).Post("/addresses", addressForm("Home", "delivery", "billing"))
	client.ActingAs(&user).Post("/addresses", addressForm("Work", "delivery"))
	client.ActingAs(&user).Post("/addresses", addressForm("Office", "billing"))
	client.AssertDatabaseCount("addresses", 4)
	client.ActingAs(&user).Post("/addresses", addressForm("Nowhere", "holiday")).AssertInvalid()
	client.ActingAs(&user).Post("/addresses", addressForm("", "billing")).AssertInvalid("street")
	client.ActingAs(&user).Get("/account").AssertProp("addresses.3.street", "Office")

	work := findAddress(t, client, "Work", models.AddressDelivery)
	path := "/addresses/" + strconv.FormatInt(work.ID, 10)
	client.ActingAs(&other).Put(path, addressForm("Stolen")).AssertNotFound()
	client.ActingAs(&other).Delete(path).AssertNotFound()
	client.ActingAs(&user).Put(path, addressForm("New work"))
	client.AssertDatabaseHas("addresses", db.Values{"id": work.ID, "street": "New work", "kind": "delivery"})
	client.ActingAs(&user).Delete(path)
	client.AssertDatabaseCount("addresses", 3)
}

func TestAPrintKeepsTheAddressesItWasSentWith(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	user, other := client.Create(factories.User), client.Create(factories.User)
	client.ActingAs(&user).Post("/addresses", addressForm("Home", "delivery", "billing"))
	client.ActingAs(&other).Post("/addresses", addressForm("Elsewhere", "delivery"))
	delivery, billing := findAddress(t, client, "Home", models.AddressDelivery), findAddress(t, client, "Home", models.AddressBilling)
	order := func(deliverTo, billTo models.Address) url.Values {
		form := submission(7)
		form.Set("delivery_address_id", strconv.FormatInt(deliverTo.ID, 10))
		form.Set("billing_address_id", strconv.FormatInt(billTo.ID, 10))

		return form
	}

	print := upload(t, client, &user)
	client.ActingAs(&user).Post(path(print, "/submission"), order(findAddress(t, client, "Elsewhere", models.AddressDelivery), billing)).AssertInvalid("delivery_address_id")
	client.ActingAs(&user).Post(path(print, "/submission"), order(delivery, delivery)).AssertInvalid("billing_address_id")
	client.ActingAs(&user).Post(path(print, "/submission"), order(delivery, billing)).AssertValid()

	client.ActingAs(&user).Put("/addresses/"+strconv.FormatInt(delivery.ID, 10), addressForm("Moved"))
	boss := admin(client)
	client.ActingAs(&boss).Get(path(print, "")).
		AssertProp("print.delivery_address.street", "Home").
		AssertProp("print.billing_address.house_number", "1a")

	next := upload(t, client, &user)
	client.ActingAs(&user).Get(path(next, "")).AssertProp("lastDelivery.id", delivery.ID).AssertProp("addresses.0.street", "Moved")
	client.ActingAs(&user).Post(path(next, "/submission"), submission(7)).AssertValid()
	client.ActingAs(&user).Get(path(next, "")).AssertProp("print.delivery_address", nil)
}
