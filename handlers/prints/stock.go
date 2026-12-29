package prints

import (
	"context"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

type filamentStock struct {
	Remaining float64 `json:"remaining"`
	// Queued is what every print that isn't finished yet needs together.
	Queued    float64  `json:"queued"`
	Spools    int      `json:"spools"`
	Locations []string `json:"locations"`
}

// stock returns the stock by filament ID, or nil when Spoolman can't be reached.
func stock(ctx context.Context) (map[int64]filamentStock, error) {
	filaments, err := services.From(ctx).Spoolman.Filaments(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "couldn't read stock from Spoolman", "error", err)

		return nil, nil
	}
	queued, err := queuedGrams(ctx)
	if err != nil {
		return nil, err
	}

	stock := make(map[int64]filamentStock, len(filaments))
	for _, filament := range filaments {
		stock[filament.ID] = filamentStock{
			Remaining: filament.Remaining, Queued: queued[filament.ID], Spools: filament.Spools, Locations: filament.Locations,
		}
	}
	for id, grams := range queued {
		if _, ok := stock[id]; !ok {
			stock[id] = filamentStock{Queued: grams, Locations: []string{}}
		}
	}

	return stock, nil
}

// queuedGrams adds up, by filament ID, what the prints that aren't finished yet need.
func queuedGrams(ctx context.Context) (map[int64]float64, error) {
	prints, err := model.Query[models.Print]().WhereIn("status", models.QueuedStatuses).Get(ctx)
	if err != nil {
		return nil, err
	}

	grams := map[int64]float64{}
	for _, print := range prints {
		if print.Filaments == nil {
			continue
		}
		for _, filament := range print.Filaments.V {
			grams[filament.ID] += filament.Grams
		}
	}

	return grams, nil
}
