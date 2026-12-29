package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addFilamentsAndPrinterToPrintsTable(ctx context.Context) error {
	err := schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.JSON("filaments").Nullable()
		table.String("printer").Nullable()
	})
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "update prints set filaments = '[' || filament || ']' where filament is not null"); err != nil {
		return err
	}

	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.DropColumn("filament")
	})
}
