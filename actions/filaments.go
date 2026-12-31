package actions

import (
	"context"
	"log/slog"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/pricing"
	"app/services"
	"app/spoolman"
)

// ChooseFilaments gives each colour of the print its filament and updates the estimate for the
// print's quantity. The caller saves the print. It returns how many different filaments there are.
func ChooseFilaments(ctx context.Context, print *models.Print, ids []int64, printers []models.Printer) (int, error) {
	filaments, err := services.From(ctx).Spoolman.Filaments(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read filaments from Spoolman", "error", err)

		return 0, invalidFilaments(lang.Get(ctx, "The filament list isn't available right now. Try again in a moment."))
	}
	slots := print.Slots()
	if len(ids) != len(slots) {
		return 0, invalidFilaments(lang.Get(ctx, "Pick a filament for every colour."))
	}

	chosen := make([]models.PrintFilament, len(slots))
	used := map[int64]bool{}
	var total pricing.Estimate
	for i, slot := range slots {
		index := slices.IndexFunc(filaments, func(f spoolman.Filament) bool { return f.ID == ids[i] })
		if index < 0 {
			return 0, invalidFilaments(lang.Get(ctx, "One of these filaments is no longer in stock."))
		}
		filament := filaments[index]

		chosen[i] = models.PrintFilament{
			ID: filament.ID, Name: filament.Name, Vendor: filament.Vendor, Material: filament.Material, Colors: filament.Colors,
		}
		used[filament.ID] = true
		if estimate := print.Estimate(ctx, filament); estimate != nil {
			part := estimate.Scale(slot.Share)
			total = total.Add(part)
			chosen[i].Grams = part.Grams * float64(print.Quantity)
		}
	}
	if most := models.MaxColors(printers); most > 0 && len(used) > most {
		return 0, invalidFilaments(lang.Get(ctx, "A print can use up to :count different filaments. Use the same one for some colours.", "count", most))
	}

	print.Filaments = &db.JSON[[]models.PrintFilament]{V: chosen}
	if print.Geometry != nil {
		print.EstimateRappen = new(total.Rappen(print.Quantity))
	}

	return len(used), nil
}

func invalidFilaments(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "filament_ids", Messages: []string{message}}}}
}
