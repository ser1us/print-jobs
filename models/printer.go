package models

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/model"
)

type Printer struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Width, Depth and Height are the build volume in millimetres.
	Width  float64 `json:"width"`
	Depth  float64 `json:"depth"`
	Height float64 `json:"height"`
	// Colors is how many filaments one print can use.
	Colors int `json:"colors"`
	// Serial matches the printer to Spoolman's active_tray field. Customers get to see printers, but not this.
	Serial    string    `json:"-"`
	CreatedAt time.Time `json:"-"`
	UpdatedAt time.Time `json:"-"`
}

// Printers returns the smallest first, so that small prints don't block a big printer.
func Printers(ctx context.Context) ([]Printer, error) {
	printers, err := model.Query[Printer]().OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(printers, func(a, b Printer) int {
		return cmp.Or(cmp.Compare(a.Width*a.Depth*a.Height, b.Width*b.Depth*b.Height), cmp.Compare(a.Colors, b.Colors))
	})

	return printers, nil
}

func (p Printer) Fits(size [3]float64, colors int) bool {
	straight := size[0] <= p.Width && size[1] <= p.Depth
	turned := size[1] <= p.Width && size[0] <= p.Depth

	return (straight || turned) && size[2] <= p.Height && colors <= p.Colors
}

// SuggestPrinter returns the ID of the first printer the print fits on, or nil.
func SuggestPrinter(printers []Printer, size [3]float64, colors int) *int64 {
	for _, printer := range printers {
		if printer.Fits(size, colors) {
			return &printer.ID
		}
	}

	return nil
}

// MaxColors is how many filaments a print can use on any printer, or 0 when no printer is set up.
func MaxColors(printers []Printer) int {
	most := 0
	for _, printer := range printers {
		most = max(most, printer.Colors)
	}

	return most
}

// SlotAt returns the part of a Spoolman location after the printer's name, like "T2" for
// "Snapmaker U1 T2", and whether the location is on this printer at all.
func (p Printer) SlotAt(location string) (string, bool) {
	if len(location) < len(p.Name) || !strings.EqualFold(location[:len(p.Name)], p.Name) {
		return "", false
	}
	slot := location[len(p.Name):]

	return strings.TrimSpace(slot), slot == "" || slot[0] == ' '
}

// HasTray reports whether a tray that OpenSpoolman writes as SERIAL_AMS_TRAY is in this printer.
func (p Printer) HasTray(tray string) bool {
	return p.Serial != "" && strings.HasPrefix(strings.ToLower(tray), strings.ToLower(p.Serial)+"_")
}
