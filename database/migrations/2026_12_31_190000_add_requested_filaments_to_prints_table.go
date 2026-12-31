package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addRequestedFilamentsToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.JSON("requested_filaments").Nullable()
	})
}
