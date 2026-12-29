// Package pricing turns a model's size into an approximate price in Swiss francs.
package pricing

import "math"

const (
	wallThickness = 0.8
	infill        = 0.15
	waste         = 1.05
)

type Rates struct {
	ElectricityPerKWh float64
	PrinterWatts      float64
	GramsPerHour      float64
	FilamentPerKg     float64
}

type Estimate struct {
	Grams       float64 `json:"grams"`
	Hours       float64 `json:"hours"`
	Filament    float64 `json:"filament"`
	Electricity float64 `json:"electricity"`
}

// Grams approximates what a slicer would report for solid walls around sparse infill.
// Volume is in mm³, area in mm² and density in g/cm³.
func Grams(volume, area, density float64) float64 {
	walls := min(volume, area*wallThickness)

	return (walls + (volume-walls)*infill) / 1000 * density * waste
}

// Estimate prices one print. Zero hours means the print time isn't known.
func (r Rates) Estimate(grams, hours, pricePerKg float64) Estimate {
	if pricePerKg <= 0 {
		pricePerKg = r.FilamentPerKg
	}
	if hours <= 0 && r.GramsPerHour > 0 {
		hours = grams / r.GramsPerHour
	}

	return Estimate{
		Grams:       grams,
		Hours:       hours,
		Filament:    grams / 1000 * pricePerKg,
		Electricity: hours * r.PrinterWatts / 1000 * r.ElectricityPerKWh,
	}
}

// Scale is the part of the estimate that one of several filaments accounts for.
func (e Estimate) Scale(share float64) Estimate {
	return Estimate{
		Grams:       e.Grams * share,
		Hours:       e.Hours * share,
		Filament:    e.Filament * share,
		Electricity: e.Electricity * share,
	}
}

func (e Estimate) Add(other Estimate) Estimate {
	return Estimate{
		Grams:       e.Grams + other.Grams,
		Hours:       e.Hours + other.Hours,
		Filament:    e.Filament + other.Filament,
		Electricity: e.Electricity + other.Electricity,
	}
}

// Rappen is the price of several copies, rounded up to the next 5 Rappen.
func (e Estimate) Rappen(quantity int) int64 {
	total := (e.Filament + e.Electricity) * float64(quantity)

	return int64(math.Ceil(total*20-1e-6)) * 5
}
