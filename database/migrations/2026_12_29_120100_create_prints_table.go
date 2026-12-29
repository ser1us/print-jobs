package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPrintsTable(ctx context.Context) error {
	return schema.Create(ctx, "prints", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("status")
		table.Text("source_url").Nullable()
		table.String("file_path").Nullable()
		table.String("mesh_path").Nullable()
		table.JSON("geometry").Nullable()
		table.Integer("quantity").Default(1)
		table.Text("notes").Nullable()
		table.JSON("filament").Nullable()
		table.Integer("estimate_rappen").Nullable()
		table.Integer("price_rappen").Nullable()
		table.Timestamp("submitted_at").Nullable()
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "status")
	})
}
