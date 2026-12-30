package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type DeliveryZone string

const (
	// ZoneDomestic is Switzerland and Liechtenstein, which cost the same.
	ZoneDomestic DeliveryZone = "domestic"
	ZoneAbroad   DeliveryZone = "abroad"
)

// DeliveryFee is what a parcel of up to MaxGrams costs.
type DeliveryFee struct {
	ID        int64        `json:"id"`
	Zone      DeliveryZone `json:"zone"`
	MaxGrams  int64        `json:"max_grams"`
	Rappen    int64        `json:"rappen"`
	CreatedAt time.Time    `json:"-"`
	UpdatedAt time.Time    `json:"-"`
}

// DeliveryFees returns the lightest parcels first.
func DeliveryFees(ctx context.Context) ([]DeliveryFee, error) {
	return model.Query[DeliveryFee]().OrderBy("max_grams").Get(ctx)
}
