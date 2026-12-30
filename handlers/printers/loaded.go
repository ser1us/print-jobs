package printers

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"strings"

	"app/models"
	"app/services"
	"app/spoolman"
)

type loadedSpool struct {
	ID       int64             `json:"id"`
	Filament spoolman.Filament `json:"filament"`
	// Remaining is what is left on this spool, and not on all of the filament's.
	Remaining float64 `json:"remaining"`
	Slot      string  `json:"slot"`
}

// loaded returns the spools in each printer by its ID, or nil when Spoolman can't be reached.
func loaded(ctx context.Context) (map[int64][]loadedSpool, error) {
	printers, err := models.Printers(ctx)
	if err != nil {
		return nil, err
	}
	spools, err := services.From(ctx).Spoolman.Spools(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read spools from Spoolman", "error", err)

		return nil, nil
	}

	loaded := map[int64][]loadedSpool{}
	for _, printer := range printers {
		found := []loadedSpool{}
		for _, spool := range spools {
			if slot, ok := slotOf(printer, spool); ok {
				found = append(found, loadedSpool{ID: spool.ID, Filament: spool.Filament, Remaining: spool.Remaining, Slot: slot})
			}
		}
		slices.SortFunc(found, func(a, b loadedSpool) int {
			return cmp.Or(cmp.Compare(a.Slot, b.Slot), cmp.Compare(a.ID, b.ID))
		})
		loaded[printer.ID] = found
	}

	return loaded, nil
}

// slotOf goes by the active tray for a printer with a serial number, and else by the location.
func slotOf(printer models.Printer, spool spoolman.Spool) (string, bool) {
	if printer.Serial == "" {
		return printer.SlotAt(spool.Location)
	}
	if !printer.HasTray(spool.ActiveTray) {
		return "", false
	}
	tray := spool.ActiveTray[len(printer.Serial)+1:]
	// This is how Bambu Lab numbers the spool holder outside of an AMS.
	if tray == "255_254" {
		return "", true
	}

	return "AMS " + strings.ReplaceAll(tray, "_", "/"), true
}
