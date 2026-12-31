package feature_test

import (
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminsSeeTheStatisticsOfAYear(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	ada := client.Create(factories.User, func(user *models.User) { user.Name = "Ada" })
	client.TravelTo(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))
	finished := sentPrint(t, client, &ada)
	client.TravelTo(time.Date(2027, 2, 3, 12, 0, 0, 0, time.UTC))
	sentPrint(t, client, &ada)
	upload(t, client, &ada)
	client.ActingAs(&boss).Put(path(finished, "/status"), url.Values{"status": {"done"}, "price": {"20"}}).AssertValid()
	client.ActingAs(&boss).Put(path(finished, "/payment"), nil).AssertValid()
	client.Refresh(&finished)

	client.ActingAs(&ada).Get("/statistics").AssertNotFound()
	client.ActingAs(&boss).Get("/statistics").AssertInertia("Statistics").
		AssertProp("year", 2027).AssertProp("years", []any{2027, 2026}).
		AssertProp("summary.totals.income", 2000).AssertProp("summary.totals.material", *finished.EstimateRappen).
		AssertProp("summary.income.1", 2000).AssertProp("summary.income.0", 0).
		AssertProp("summary.totals.orders", 1).AssertProp("summary.totals.finished", 0).
		AssertProp("summary.customers.0.name", "Ada").AssertProp("summary.filaments", []any{})
	client.ActingAs(&boss).Get("/statistics?year=2026").
		AssertProp("summary.totals.income", 0).AssertProp("summary.orders.11", 1).
		AssertProp("summary.totals.finished", 1).AssertProp("summary.totals.copies", 2).
		AssertProp("summary.filaments.0.name", "Red").AssertProp("summary.printers.0.prints", 1)
	client.ActingAs(&boss).Get("/statistics?year=1999").AssertProp("year", 2027)
}
