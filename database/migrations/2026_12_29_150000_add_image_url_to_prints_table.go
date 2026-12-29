package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImageURLToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.Text("image_url").Nullable()
	})
}
