package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAddressesTable(ctx context.Context) error {
	return schema.Create(ctx, "addresses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("name")
		table.String("street")
		table.String("house_number")
		table.String("zip")
		table.String("city")
		table.String("country")
		table.Timestamps()

		table.Index("user_id", "kind")
	})
}
