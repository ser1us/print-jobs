package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addColorWishesToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.JSON("color_wishes").Nullable()
	})
}
