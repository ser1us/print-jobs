package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestSearchingPrints(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	ada := client.Create(factories.User, func(user *models.User) { user.Name = "Ada Müller" })
	bob := client.Create(factories.User, func(user *models.User) { user.Name = "Bob" })
	first, second := sentPrint(t, client, &ada), sentPrint(t, client, &bob)
	client.Refresh(&first)
	first.Title = "Überraschung"
	if err := model.Save(client.Context(), &first); err != nil {
		t.Fatal(err)
	}
	upload(t, client, &bob)

	for query, total := range map[string]int{
		"überRASCHUNG": 1, "MÜLLER red": 1, "müller tetra": 0, "sunlu": 2, "tetra": 1, "": 0, "   ": 0, "nothing": 0,
		fmt.Sprintf("#%d", second.ID): 1, "#999": 0,
	} {
		client.ActingAs(&boss).Get("/search?q="+url.QueryEscape(query)).AssertInertia("Search").AssertProp("total", total)
	}
	client.ActingAs(&ada).Get("/search?q=sunlu").AssertProp("total", 1).AssertProp("prints.0.id", first.ID)
	client.ActingAs(&bob).Get("/search?q=tetra").AssertProp("total", 2)
	client.ActingAs(&bob).Get("/search?q=ada").AssertProp("total", 0)
}
