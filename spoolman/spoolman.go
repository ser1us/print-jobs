// Package spoolman reads the filaments in stock from a Spoolman server.
package spoolman

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const defaultDensity = 1.24

type Client struct {
	url string
}

func NewClient(url string) *Client {
	return &Client{url: strings.TrimRight(url, "/")}
}

// Filament is one kind of filament, with its stock added up over every spool.
type Filament struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Vendor    string   `json:"vendor"`
	Material  string   `json:"material"`
	Colors    []string `json:"colors"`
	Remaining float64  `json:"remaining"`
	Spools    int      `json:"-"`
	Locations []string `json:"-"`
	// ActiveTrays are the printer trays that OpenSpoolman says it's in, as SERIAL_AMS_TRAY.
	ActiveTrays []string `json:"-"`
	Density     float64  `json:"-"`
	PricePerKg  float64  `json:"-"`
}

type spool struct {
	ID        int64    `json:"id"`
	Price     *float64 `json:"price"`
	Remaining *float64 `json:"remaining_weight"`
	Archived  bool     `json:"archived"`
	Location  *string  `json:"location"`
	Extra     struct {
		// ActiveTray is JSON inside of a string, like every extra field of Spoolman.
		ActiveTray string `json:"active_tray"`
	} `json:"extra"`
	Filament struct {
		ID     int64   `json:"id"`
		Name   *string `json:"name"`
		Vendor *struct {
			Name string `json:"name"`
		} `json:"vendor"`
		Material    *string  `json:"material"`
		Price       *float64 `json:"price"`
		Weight      *float64 `json:"weight"`
		Density     float64  `json:"density"`
		Color       *string  `json:"color_hex"`
		MultiColors *string  `json:"multi_color_hexes"`
	} `json:"filament"`
}

// Spool is a single spool and where it is.
type Spool struct {
	ID        int64
	Filament  Filament
	Remaining float64
	Location  string
	// ActiveTray is the printer tray that OpenSpoolman says it's in, as SERIAL_AMS_TRAY.
	ActiveTray string
}

// Spools returns every spool that isn't archived, the empty ones too.
func (c *Client) Spools(ctx context.Context) ([]Spool, error) {
	found, err := c.fetch(ctx)
	if err != nil {
		return nil, err
	}

	spools := []Spool{}
	for _, s := range found {
		if !s.Archived {
			spools = append(spools, Spool{
				ID: s.ID, Filament: *s.describe(), Remaining: value(s.Remaining), Location: value(s.Location), ActiveTray: s.activeTray(),
			})
		}
	}

	return spools, nil
}

func (c *Client) fetch(ctx context.Context) ([]spool, error) {
	if c.url == "" {
		return nil, errors.New("spoolman: SPOOLMAN_URL is not set")
	}

	return httpclient.Timeout(5 * time.Second).GetJSON[[]spool](ctx, c.url+"/api/v1/spool")
}

func (c *Client) Filaments(ctx context.Context) ([]Filament, error) {
	spools, err := c.fetch(ctx)
	if err != nil {
		return nil, err
	}

	byID := map[int64]*Filament{}
	for _, s := range spools {
		if s.Archived || value(s.Remaining) <= 0 {
			continue
		}
		filament, ok := byID[s.Filament.ID]
		if !ok {
			filament = s.describe()
			byID[s.Filament.ID] = filament
		}
		filament.Remaining += *s.Remaining
		filament.Spools++
		if location := value(s.Location); location != "" && !slices.Contains(filament.Locations, location) {
			filament.Locations = append(filament.Locations, location)
		}
		if tray := s.activeTray(); tray != "" {
			filament.ActiveTrays = append(filament.ActiveTrays, tray)
		}
		filament.PricePerKg = max(filament.PricePerKg, s.pricePerKg())
	}

	filaments := make([]Filament, 0, len(byID))
	for _, filament := range byID {
		filaments = append(filaments, *filament)
	}
	slices.SortFunc(filaments, func(a, b Filament) int {
		return cmp.Or(cmp.Compare(a.Material, b.Material), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})

	return filaments, nil
}

func (s spool) describe() *Filament {
	f := s.Filament
	filament := &Filament{
		ID:        f.ID,
		Name:      value(f.Name),
		Material:  value(f.Material),
		Density:   f.Density,
		Colors:    []string{},
		Locations: []string{},
	}
	if filament.Density <= 0 {
		filament.Density = defaultDensity
	}
	if f.Vendor != nil {
		filament.Vendor = f.Vendor.Name
	}
	for color := range strings.SplitSeq(cmp.Or(value(f.MultiColors), value(f.Color)), ",") {
		if color = strings.TrimPrefix(strings.TrimSpace(color), "#"); len(color) >= 6 {
			filament.Colors = append(filament.Colors, "#"+color[:6])
		}
	}

	return filament
}

func (s spool) activeTray() string {
	var tray string
	if json.Unmarshal([]byte(s.Extra.ActiveTray), &tray) != nil {
		return ""
	}

	return tray
}

func (s spool) pricePerKg() float64 {
	price := cmp.Or(value(s.Price), value(s.Filament.Price))
	weight := cmp.Or(value(s.Filament.Weight), 1000)

	return price / weight * 1000
}

func value[T any](pointer *T) T {
	if pointer == nil {
		var zero T
		return zero
	}

	return *pointer
}
