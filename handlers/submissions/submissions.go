package submissions

import (
	"context"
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
	"app/printers"
	"app/services"
	"app/spoolman"
)

type NewSubmission struct {
	// FilamentIDs holds one filament for each colour of the model.
	FilamentIDs []int64 `json:"filament_ids"`
	Quantity    int     `json:"quantity"`
	Notes       *string `json:"notes"`
}

func (f *NewSubmission) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FilamentIDs, rule.Required, rule.Max(64)),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Notes, rule.Max(2000)),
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
	if len(used) > printers.MaxColors {
		return web.Invalid("filament_ids", lang.Get(r, "A print can use up to :count different filaments. Use the same one for some colours.", "count", printers.MaxColors))
	}

	if size := print.LargestSize(); size != nil {
		print.EstimateRappen = new(total.Rappen(form.Quantity))
		print.Printer = printers.Suggest(*size, len(used))
	}
	print.Filaments = &db.JSON[[]models.PrintFilament]{V: chosen}
	print.Quantity = form.Quantity
	print.Notes = form.Notes
	print.Status = models.PrintSubmitted
	print.SubmittedAt = new(date.Now(r))
	if err := model.Save(r, &print); err != nil {
		return web.Fail(err)
	}

	if user := models.CurrentUser(r); !models.IsOwner(r, user) {
		jobs.DispatchNotifyAdmin(r, func(ctx context.Context) jobs.NotifyAdmin {
			return jobs.NotifyAdmin{
				Title:   lang.Get(ctx, "New print to review"),
				Message: fmt.Sprintf("%s: %s", user.Name, print.Title),
				Path:    fmt.Sprintf("/prints/%d", print.ID),
			}
		})
	}

	inertia.Flash(r, "status", lang.Get(r, "Sent! You'll see the final price here once it's been checked."))

	return web.RedirectRoute("prints.show", &print)
}
