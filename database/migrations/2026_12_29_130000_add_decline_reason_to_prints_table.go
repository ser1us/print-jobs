package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDeclineReasonToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.Text("decline_reason").Nullable()
	})
}
