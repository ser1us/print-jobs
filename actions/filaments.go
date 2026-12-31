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
	filaments, err := availableFilaments(ctx)
	if err != nil {
		return 0, err
	}
	slots := print.Slots()
	if len(ids) != len(slots) {
		return 0, invalidFilaments(lang.Get(ctx, "Pick a filament for every colour."))
	}

	chosen := make([]models.PrintFilament, len(slots))
	used := map[int64]bool{}
	var total pricing.Estimate
	for i, slot := range slots {
		filament, ok := findFilament(filaments, ids[i])
		if !ok {
			return 0, invalidFilaments(lang.Get(ctx, "One of these filaments is no longer in stock."))
		}

		chosen[i] = copyFilament(filament)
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

// ReplaceFilament sets what one colour of a sent print is really made of, and updates the estimate.
// The caller saves the print.
func ReplaceFilament(ctx context.Context, print *models.Print, slot int, id int64) error {
	filaments, err := availableFilaments(ctx)
	if err != nil {
		return err
	}
	filament, ok := findFilament(filaments, id)
	if !ok {
		return invalidFilaments(lang.Get(ctx, "One of these filaments is no longer in stock."))
	}
	replacement := copyFilament(filament)
	if estimate := print.Estimate(ctx, filament); estimate != nil && slot < len(print.Slots()) {
		replacement.Grams = estimate.Scale(print.Slots()[slot].Share).Grams * float64(print.Quantity)
	}
	if err := replace(ctx, print, slot, replacement); err != nil {
		return err
	}

	var total pricing.Estimate
	for i, slot := range print.Slots() {
		// The old estimate stays when the cost of a filament isn't known anymore.
		filament, ok := findFilament(filaments, print.Filaments.V[i].ID)
		if !ok {
			return nil
		}
		estimate := print.Estimate(ctx, filament)
		if estimate == nil {
			return nil
		}
		total = total.Add(estimate.Scale(slot.Share))
	}
	print.EstimateRappen = new(total.Rappen(print.Quantity))

	return nil
}

// ReplaceWithOwnFilament is like ReplaceFilament for a filament that isn't in Spoolman. Its weight
// and cost aren't known, so the ones from before stay.
func ReplaceWithOwnFilament(ctx context.Context, print *models.Print, slot int, filament models.PrintFilament) error {
	if print.Filaments != nil && slot < len(print.Filaments.V) {
		filament.Grams = print.Filaments.V[slot].Grams
	}

	return replace(ctx, print, slot, filament)
}

func replace(ctx context.Context, print *models.Print, slot int, filament models.PrintFilament) error {
	if print.Filaments == nil || len(print.Filaments.V) != len(print.Slots()) || slot >= len(print.Filaments.V) {
		return invalidFilaments(lang.Get(ctx, "This print has no such colour."))
	}
	print.ReplaceFilament(slot, filament)

	return nil
}

func availableFilaments(ctx context.Context) ([]spoolman.Filament, error) {
	filaments, err := services.From(ctx).Spoolman.Filaments(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read filaments from Spoolman", "error", err)

		return nil, invalidFilaments(lang.Get(ctx, "The filament list isn't available right now. Try again in a moment."))
	}

	return filaments, nil
}

func findFilament(filaments []spoolman.Filament, id int64) (spoolman.Filament, bool) {
	index := slices.IndexFunc(filaments, func(f spoolman.Filament) bool { return f.ID == id })
	if index < 0 {
		return spoolman.Filament{}, false
	}

	return filaments[index], true
}

func copyFilament(filament spoolman.Filament) models.PrintFilament {
	return models.PrintFilament{
		ID: filament.ID, Name: filament.Name, Vendor: filament.Vendor, Material: filament.Material, Colors: filament.Colors,
	}
}

func invalidFilaments(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "filament_ids", Messages: []string{message}}}}
}
