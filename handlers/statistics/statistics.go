// Package statistics sums up a year of prints for the admins.
package statistics

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// maxRanked is how many filaments and customers are listed.
const maxRanked = 8

type totals struct {
	// Income is from the prints that were paid in the year.
	Income   int64 `json:"income"`
	Delivery int64 `json:"delivery"`
	Material int64 `json:"material"`
	// Orders were sent in the year, and Finished are the ones of them that are printed.
	Orders   int     `json:"orders"`
	Finished int     `json:"finished"`
	Copies   int     `json:"copies"`
	Grams    float64 `json:"grams"`
}

type filamentUse struct {
	Name   string   `json:"name"`
	Vendor string   `json:"vendor"`
	Colors []string `json:"colors"`
	Grams  float64  `json:"grams"`
}

type customerIncome struct {
	Name   string `json:"name"`
	Rappen int64  `json:"rappen"`
}

type printerUse struct {
	// Name is empty for prints without a printer.
	Name   string `json:"name"`
	Prints int    `json:"prints"`
}

type summary struct {
	Totals    totals           `json:"totals"`
	Income    [12]int64        `json:"income"`
	Orders    [12]int          `json:"orders"`
	Filaments []filamentUse    `json:"filaments"`
	Customers []customerIncome `json:"customers"`
	Printers  []printerUse     `json:"printers"`
}

func Index(r *web.Request) *web.Response {
	prints, err := model.Query[models.Print]().With("user").WhereNe("status", models.PrintDraft).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	printers, err := models.Printers(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	years := yearsOf(prints, now)
	year := now.Year()
	if asked, err := strconv.Atoi(r.URL.Query().Get("year")); err == nil && slices.Contains(years, asked) {
		year = asked
	}

	return inertia.Render("Statistics", inertia.Props{
		"year": year, "years": years, "summary": summarize(prints, printers, year, now.Location()),
	})
}

func yearsOf(prints []models.Print, now time.Time) []int {
	years := map[int]bool{now.Year(): true}
	for _, print := range prints {
		for _, at := range []*time.Time{print.SubmittedAt, print.PaidAt} {
			if at != nil {
				years[at.In(now.Location()).Year()] = true
			}
		}
	}

	return slices.SortedFunc(maps.Keys(years), func(a, b int) int { return cmp.Compare(b, a) })
}

func summarize(prints []models.Print, printers []models.Printer, year int, location *time.Location) summary {
	var sum summary
	filaments := map[int64]*filamentUse{}
	customers := map[int64]*customerIncome{}
	used := map[string]int{}
	names := map[int64]string{}
	for _, printer := range printers {
		names[printer.ID] = printer.Name
	}

	for _, print := range prints {
		if month, ok := monthIn(print.PaidAt, year, location); ok && print.PriceRappen != nil {
			sum.Income[month] += *print.PriceRappen
			sum.Totals.Income += *print.PriceRappen
			sum.Totals.Delivery += value(print.DeliveryRappen)
			sum.Totals.Material += value(print.EstimateRappen)
			if customers[print.UserID] == nil {
				customers[print.UserID] = &customerIncome{Name: print.User.Name}
			}
			customers[print.UserID].Rappen += *print.PriceRappen
		}

		month, ok := monthIn(print.SubmittedAt, year, location)
		if !ok {
			continue
		}
		sum.Orders[month]++
		sum.Totals.Orders++
		if print.Status != models.PrintDone && print.Status != models.PrintCollected {
			continue
		}
		sum.Totals.Finished++
		sum.Totals.Copies += print.Quantity
		used[names[value(print.PrinterID)]]++
		if print.Filaments == nil {
			continue
		}
		for _, filament := range print.Filaments.V {
			sum.Totals.Grams += filament.Grams
			if filaments[filament.ID] == nil {
				filaments[filament.ID] = &filamentUse{Name: filament.Name, Vendor: filament.Vendor, Colors: filament.Colors}
			}
			filaments[filament.ID].Grams += filament.Grams
		}
	}

	sum.Filaments = ranked(filaments, func(f *filamentUse) float64 { return f.Grams })
	sum.Customers = ranked(customers, func(c *customerIncome) float64 { return float64(c.Rappen) })
	sum.Printers = []printerUse{}
	for name, count := range used {
		sum.Printers = append(sum.Printers, printerUse{Name: name, Prints: count})
	}
	slices.SortFunc(sum.Printers, func(a, b printerUse) int {
		return cmp.Or(cmp.Compare(b.Prints, a.Prints), cmp.Compare(a.Name, b.Name))
	})

	return sum
}

// monthIn returns the month from 0 to 11, if the time is in the year.
func monthIn(at *time.Time, year int, location *time.Location) (int, bool) {
	if at == nil || at.In(location).Year() != year {
		return 0, false
	}

	return int(at.In(location).Month()) - 1, true
}

// ranked returns the largest ones first, without those that have nothing.
func ranked[T any](byID map[int64]*T, amount func(*T) float64) []T {
	ids := slices.SortedFunc(maps.Keys(byID), func(a, b int64) int {
		return cmp.Or(cmp.Compare(amount(byID[b]), amount(byID[a])), cmp.Compare(a, b))
	})
	largest := []T{}
	for _, id := range ids {
		if len(largest) < maxRanked && amount(byID[id]) > 0 {
			largest = append(largest, *byID[id])
		}
	}

	return largest
}

func value(pointer *int64) int64 {
	if pointer == nil {
		return 0
	}

	return *pointer
}
