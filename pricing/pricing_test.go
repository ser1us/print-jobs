package pricing

import (
	"math"
	"testing"
)

func TestGramsCountsThinPartsAsSolid(t *testing.T) {
	if got, want := Grams(1000, 5000, 1.24), 1.24*waste; math.Abs(got-want) > 1e-9 {
		t.Errorf("thin part = %v, want %v", got, want)
	}
	if solid := 1000 * 1.24 * waste; Grams(1_000_000, 60_000, 1.24) >= solid/2 {
		t.Error("a large block should be mostly infill")
	}
}

func TestEstimateAddsFilamentAndElectricity(t *testing.T) {
	rates := Rates{ElectricityPerKWh: 0.30, PrinterWatts: 100, GramsPerHour: 20, FilamentPerKg: 15}

	got := rates.Estimate(100, 0, 0)
	if got.Hours != 5 || math.Abs(got.Filament-1.5) > 1e-9 || math.Abs(got.Electricity-0.15) > 1e-9 {
		t.Errorf("unexpected estimate %+v", got)
	}
	if rappen := got.Rappen(1); rappen != 165 {
		t.Errorf("one copy = %d", rappen)
	}
	if rappen := got.Rappen(3); rappen != 495 {
		t.Errorf("three copies = %d", rappen)
	}
	if rappen := rates.Estimate(1, 0, 10).Rappen(1); rappen != 5 {
		t.Errorf("small print = %d", rappen)
	}
}
