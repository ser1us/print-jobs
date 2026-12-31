package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCustomersOnlyPickAColour(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := upload(t, client, &customer)
	form := submission(7)

	form["color_wishes[]"] = []string{"red"}
	client.ActingAs(&customer).Post(path(print, "/submission"), form).AssertInvalid("color_wishes.0")
	form["color_wishes[]"] = []string{"#ff0000", "#00ff00"}
	client.ActingAs(&customer).Post(path(print, "/submission"), form).AssertInvalid("color_wishes")
	form["color_wishes[]"] = []string{"#ee1100"}
	client.ActingAs(&customer).Post(path(print, "/submission"), form).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).
		AssertProp("print.color_wishes", []any{"#ee1100"}).AssertProp("filaments", nil)

	choice := func(id string) url.Values { return url.Values{"filament_ids[]": {id}} }
	client.ActingAs(&customer).Put(path(print, "/filaments"), choice("9")).AssertNotFound()
	client.ActingAs(&boss).Put(path(print, "/filaments"), choice("99")).AssertInvalid("filament_ids")
	client.ActingAs(&boss).Put(path(print, "/filaments"), choice("9")).AssertValid()
	client.Refresh(&print)
	if print.Filaments.V[0].Name != "Teal" || print.Filaments.V[0].Grams <= 0 || print.ColorWishes.V[0] != "#ee1100" {
		t.Errorf("unexpected print %+v", print)
	}

	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"done"}, "price": {"5"}}).AssertValid()
	client.ActingAs(&boss).Put(path(print, "/filaments"), choice("7")).AssertInvalid("filament_ids")
}

func TestPickingAFilamentLeavesNoColourWish(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	customer := client.Create(factories.User)
	print := sentPrint(t, client, &customer)
	client.Refresh(&print)
	if print.Status != models.PrintSubmitted || print.ColorWishes != nil {
		t.Errorf("unexpected print %+v", print)
	}
}
