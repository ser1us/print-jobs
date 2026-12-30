package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNeededByAndQuotesToPrintsTable(ctx context.Context) error {
	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.Date("needed_by").Nullable()
		table.Boolean("quote_requested").Default(false)
		table.Integer("quote_accepted_rappen").Nullable()
		table.Boolean("quote_declined").Default(false)
	})
}
