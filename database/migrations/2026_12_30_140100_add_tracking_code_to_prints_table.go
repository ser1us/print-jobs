package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTrackingCodeToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.String("tracking_code").Nullable()
	})
}
