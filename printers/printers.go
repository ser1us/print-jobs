// Package printers lists the printers in the workshop and what fits on them.
package printers

type Printer struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Size is the build volume in millimetres.
	Size [3]float64 `json:"size"`
	// Colors is how many filaments one print can use.
	Colors int `json:"colors"`
}

// All is ordered by preference, so small single-colour prints go to the first printer.
var All = []Printer{
	{ID: "a1-mini", Name: "Bambu Lab A1 mini", Size: [3]float64{180, 180, 180}, Colors: 1},
	{ID: "u1", Name: "Snapmaker U1", Size: [3]float64{270, 270, 270}, Colors: 4},
}

const MaxColors = 4

func IDs() []string {
	ids := make([]string, len(All))
	for i, printer := range All {
		ids[i] = printer.ID
	}

	return ids
}

func (p Printer) Fits(size [3]float64, colors int) bool {
	straight := size[0] <= p.Size[0] && size[1] <= p.Size[1]
	turned := size[1] <= p.Size[0] && size[0] <= p.Size[1]

	return (straight || turned) && size[2] <= p.Size[2] && colors <= p.Colors
}

// Suggest returns the ID of the first printer the print fits on, or nil.
func Suggest(size [3]float64, colors int) *string {
	for _, printer := range All {
		if printer.Fits(size, colors) {
			return &printer.ID
		}
	}

	return nil
}
