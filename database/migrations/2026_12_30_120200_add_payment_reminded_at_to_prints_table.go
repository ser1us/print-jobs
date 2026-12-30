package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPaymentRemindedAtToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.Timestamp("payment_reminded_at").Nullable()
	})
}
