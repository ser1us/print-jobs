package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAddressesToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.JSON("delivery_address").Nullable()
		table.JSON("billing_address").Nullable()
	})
}
