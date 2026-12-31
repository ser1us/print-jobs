package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/webtest"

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

	choose := func(user *models.User, id int) *webtest.Response {
		return client.ActingAs(user).PutJSON(path(print, "/filaments"), map[string]any{"slot": 0, "filament_id": id})
	}
	choose(&customer, 9).AssertNotFound()
	choose(&boss, 99).AssertInvalid("filament_ids")
	choose(&boss, 9).AssertValid()
	client.Refresh(&print)
	if print.Filaments.V[0].Name != "Teal" || print.Filaments.V[0].Grams <= 0 || print.ColorWishes.V[0] != "#ee1100" || print.RequestedFilaments != nil {
		t.Errorf("unexpected print %+v", print)
	}
}

func TestAdminsSetTheActualFilament(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss, customer := admin(client), client.Create(factories.User)
	print := sentPrint(t, client, &customer)
	client.ActingAs(&boss).Put(path(print, "/status"), url.Values{"status": {"done"}, "price": {"5"}}).AssertValid()

	change := func(body map[string]any) *webtest.Response {
		return client.ActingAs(&boss).PutJSON(path(print, "/filaments"), body)
	}
	change(map[string]any{"slot": 0, "name": "Gift from Bob", "material": "PLA"}).AssertInvalid("color")
	change(map[string]any{"slot": 1, "filament_id": 9}).AssertInvalid("filament_ids")
	change(map[string]any{"slot": 0, "name": "Gift from Bob", "material": "PLA", "color": "#00ff00"}).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).
		AssertProp("print.filaments.0.name", "Gift from Bob").AssertProp("print.requested_filaments.0.name", "Red")
	client.Refresh(&print)
	if print.Filaments.V[0].ID >= 0 || print.Filaments.V[0].Grams <= 0 {
		t.Errorf("unexpected filament %+v", print.Filaments.V[0])
	}

	next, others := upload(t, client, &customer), upload(t, client, &boss)
	client.ActingAs(&customer).Get(path(next, "")).
		AssertProp("earlierColors.0.color", "#00ff00").AssertProp("earlierColors.0.name", "Gift from Bob").AssertPropMissing("earlierColors.1")
	client.ActingAs(&boss).Get(path(others, "")).AssertPropMissing("earlierColors.0")

	change(map[string]any{"slot": 0, "filament_id": 9}).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).
		AssertProp("print.filaments.0.name", "Teal").AssertProp("print.requested_filaments.0.name", "Red")
	change(map[string]any{"slot": 0, "filament_id": 7}).AssertValid()
	client.ActingAs(&customer).Get(path(print, "")).AssertProp("print.requested_filaments", nil)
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
