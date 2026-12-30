package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSerialToPrintersTable(ctx context.Context) error {
	return schema.Alter(ctx, "printers", func(table *schema.Blueprint) {
		table.String("serial").Default("")
	})
}
