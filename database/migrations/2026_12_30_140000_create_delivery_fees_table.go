package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createDeliveryFeesTable starts with the list prices of PostPac Economy.
func createDeliveryFeesTable(ctx context.Context) error {
	err := schema.Create(ctx, "delivery_fees", func(table *schema.Blueprint) {
		table.ID()
		table.String("zone")
		table.Integer("max_grams")
		table.Integer("rappen")
		table.Timestamps()

		table.Unique("zone", "max_grams")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `insert into delivery_fees (zone, max_grams, rappen, created_at, updated_at) values
		('domestic', 2000, 900, current_timestamp, current_timestamp),
		('domestic', 10000, 1200, current_timestamp, current_timestamp),
		('domestic', 30000, 2100, current_timestamp, current_timestamp)`)
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.Integer("delivery_rappen").Nullable()
	})
}
