package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
)

const webhook = "http://homeassistant.test/api/webhook/secret"

var withWebhook = laraveltest.Env(map[string]string{"HOME_ASSISTANT_WEBHOOK_URL": webhook})

func TestTheBoardAddsUpWhatTheQueueNeeds(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	boss := admin(client)
	customer := client.Create(factories.User)

	var needed float64
	for range 2 {
		print := upload(t, client, &customer)
		client.ActingAs(&customer).Post(path(print, "/submission"), submission(7)).AssertRedirect(path(print, ""))
		client.Refresh(&print)
		needed += print.Filaments.V[0].Grams
	}
	declined := upload(t, client, &customer)
	client.ActingAs(&customer).Post(path(declined, "/submission"), submission(7))
	client.ActingAs(&boss).Put(path(declined, "/status"), url.Values{"status": {string(models.PrintDeclined)}})

	client.ActingAs(&boss).Get("/").AssertInertia("Prints/Board").LoadDeferredProps().
		AssertProp("stock.7.remaining", 500).
		AssertProp("stock.7.queued", needed).
		AssertProp("stock.7.locations.0", "Shelf").
		AssertProp("stock.9.queued", 0)
}

func TestTheActiveTrayCountsMoreThanAnOldLocation(t *testing.T) {
	client := tests.New(t)
	spool := func(id int, location, tray string) map[string]any {
		return map[string]any{
			"id": id, "location": location, "remaining_weight": 500, "extra": map[string]any{"active_tray": tray},
			"filament": map[string]any{"id": id, "name": "Red", "material": "PLA"},
		}
	}
	httpclienttest.New(client).Respond("spoolman.test/*", httpclienttest.JSON([]any{
		spool(7, "Mini A255", `""`), spool(8, "", `"SERIAL1_255_254"`), spool(9, "Large T2", `""`),
	}))
	client.Create(factories.Printer, func(printer *models.Printer) { printer.Name, printer.Serial = "Mini", "SERIAL1" })
	client.Create(factories.Printer, func(printer *models.Printer) { printer.Name = "Large" })
	boss := admin(client)

	client.ActingAs(&boss).Get("/").LoadDeferredProps().
		AssertProp("stock.7.locations", []any{}).
		AssertProp("stock.8.locations", []any{"Mini"}).
		AssertProp("stock.9.locations", []any{"Large T2"}).
		AssertPropMissing("printers.0.serial")
	client.ActingAs(&boss).Get("/printers").AssertProp("printers.0.serial", "SERIAL1").LoadDeferredProps().
		AssertPropCount("loaded.1", 1).
		AssertProp("loaded.1.0.id", 8).
		AssertProp("loaded.1.0.slot", "").
		AssertPropCount("loaded.2", 1).
		AssertProp("loaded.2.0.filament.name", "Red").
		AssertProp("loaded.2.0.remaining", 500).
		AssertProp("loaded.2.0.slot", "T2")
}

func TestCustomersCanOrderMoreThanIsInStock(t *testing.T) {
	client := tests.New(t)
	fakeSpoolman(client)
	customer := client.Create(factories.User)
	print := upload(t, client, &customer)

	client.ActingAs(&customer).Post(path(print, "/submission"), submission(8)).AssertRedirect(path(print, ""))
	client.Refresh(&print)
	needed := print.Filaments.V[0].Grams

	client.ActingAs(&customer).Get(path(print, "")).LoadDeferredProps().
		AssertProp("stock.8.remaining", 1).
		AssertProp("stock.8.queued", needed)

	draft := upload(t, client, &customer)
	client.ActingAs(&customer).Get(path(draft, "")).
		AssertProp("filaments.0.name", "Nearly empty").
		AssertProp("filaments.0.queued", needed)
}

func TestTheAdminIsNotifiedAboutNewPrintsAndPeople(t *testing.T) {
	client := tests.New(t, withWebhook)
	fakeSpoolman(client)
	queued := queuetest.New(client)
	boss := admin(client)
	customer := client.Create(factories.User, func(user *models.User) { user.Name = "Ada" })

	own := upload(t, client, &boss)
	client.ActingAs(&boss).Post(path(own, "/submission"), submission(7))
	queued.AssertNothingPushed()

	print := upload(t, client, &customer)
	client.ActingAs(&customer).Post(path(print, "/submission"), submission(7))
	queued.AssertPushed(func(job queuetest.Job[jobs.NotifyAdmin]) bool {
		return job.Job.Message == "Ada: Tetra" && job.Job.Path == "/prints/"+strconv.FormatInt(print.ID, 10)
	})
}

func TestNotificationsGoToHomeAssistant(t *testing.T) {
	client := tests.New(t, withWebhook)
	fake := httpclienttest.New(client).Respond("homeassistant.test/*", httpclienttest.Text(""))

	if err := (jobs.NotifyAdmin{Title: "New sign-up", Message: "Ada is waiting for approval.", Path: "/people"}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	fake.AssertSent(func(req *httpclienttest.Request) bool { return req.URL == webhook })
}
