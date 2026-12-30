package submissions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
	"app/pricing"
	"app/services"
	"app/spoolman"
)

type NewSubmission struct {
	// FilamentIDs holds one filament for each colour of the model.
	FilamentIDs []int64    `json:"filament_ids"`
	Quantity    int        `json:"quantity"`
	Notes       *string    `json:"notes"`
	NeededBy    *date.Date `json:"needed_by"`
	// QuoteRequested means that nothing is printed until the customer accepts the price.
	QuoteRequested bool `json:"quote_requested"`
	// DeliveryAddressID is nil when the customer picks the print up.
	DeliveryAddressID *int64 `json:"delivery_address_id"`
	BillingAddressID  *int64 `json:"billing_address_id"`
}

func (f *NewSubmission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FilamentIDs, rule.Required, rule.Max(64)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(2000)),
		rule.Field(&f.NeededBy, rule.TodayOrAfter),
	)
}

func Store(r *web.Request) *web.Response {
	print, err := model.FromRoute[models.Print](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditPrint(&print)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewSubmission]()
	if err != nil {
		return web.Fail(err)
	}

	delivery, err := findAddress(r, form.DeliveryAddressID, models.AddressDelivery)
	if err != nil {
		return web.Fail(err)
	}
	billing, err := findAddress(r, form.BillingAddressID, models.AddressBilling)
	if err != nil {
		return web.Fail(err)
	}

	filaments, err := services.From(r).Spoolman.Filaments(r)
	if err != nil {
		slog.ErrorContext(r, "couldn't read filaments from Spoolman", "error", err)

		return web.Invalid("filament_ids", lang.Get(r, "The filament list isn't available right now. Try again in a moment."))
	}
	slots := print.Slots()
	if len(form.FilamentIDs) != len(slots) {
		return web.Invalid("filament_ids", lang.Get(r, "Pick a filament for every colour."))
	}

	chosen := make([]models.PrintFilament, len(slots))
	used := map[int64]bool{}
	var total pricing.Estimate
	for i, slot := range slots {
		index := slices.IndexFunc(filaments, func(f spoolman.Filament) bool { return f.ID == form.FilamentIDs[i] })
		if index < 0 {
			return web.Invalid("filament_ids", lang.Get(r, "One of these filaments is no longer in stock."))
		}
		filament := filaments[index]

		chosen[i] = models.PrintFilament{
			ID: filament.ID, Name: filament.Name, Vendor: filament.Vendor, Material: filament.Material, Colors: filament.Colors,
		}
		used[filament.ID] = true
		if estimate := print.Estimate(r, filament); estimate != nil {
			part := estimate.Scale(slot.Share)
			total = total.Add(part)
			chosen[i].Grams = part.Grams * float64(form.Quantity)
		}
	}
	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}
	if most := models.MaxColors(printers); most > 0 && len(used) > most {
		return web.Invalid("filament_ids", lang.Get(r, "A print can use up to :count different filaments. Use the same one for some colours.", "count", most))
	}

	if size := print.LargestSize(); size != nil {
		print.EstimateRappen = new(total.Rappen(form.Quantity))
		print.PrinterID = models.SuggestPrinter(printers, *size, len(used))
	}
	print.Filaments = &db.JSON[[]models.PrintFilament]{V: chosen}
	print.Quantity = form.Quantity
	print.Notes = form.Notes
	print.NeededBy = form.NeededBy
	print.QuoteRequested = form.QuoteRequested
	print.DeliveryAddress = delivery
	print.BillingAddress = billing
	print.Status = models.PrintSubmitted
	print.SubmittedAt = new(date.Now(r))
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	if user := models.CurrentUser(r); !models.IsOwner(r, user) {
		jobs.DispatchNotifyAdmin(r, func(ctx context.Context) jobs.NotifyAdmin {
			return jobs.NotifyAdmin{
				Title:   title(ctx, &print),
				Message: fmt.Sprintf("%s: %s", user.Name, print.Title),
				Path:    fmt.Sprintf("/prints/%d", print.ID),
			}
		})
	}

	inertia.Flash(r, "status", lang.Get(r, "Sent! You'll see the final price here once it's been checked."))

	return web.RedirectRoute("prints.show", &print)
}

func title(ctx context.Context, print *models.Print) string {
	if print.QuoteRequested {
		return lang.Get(ctx, "New quote to make")
	}

	return lang.Get(ctx, "New print to review")
}

// findAddress copies one of the customer's own addresses, or returns nil when none was chosen.
func findAddress(r *web.Request, id *int64, kind models.AddressKind) (*db.JSON[models.PrintAddress], error) {
	if id == nil {
		return nil, nil
	}
	address, err := model.Query[models.Address]().
		WhereEq("id", *id).WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("kind", kind).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &web.InputError{Fields: validation.Errors{{
			Field: string(kind) + "_address_id", Messages: []string{lang.Get(r, "This address is gone. Pick another one.")},
		}}}
	}
	if err != nil {
		return nil, err
	}

	return address.ForPrint(), nil
}
