package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createPrintersTable moves the printers out of the code. Installations from before keep the two
// printers that were built in, and new ones start without any.
func createPrintersTable(ctx context.Context) error {
	err := schema.Create(ctx, "printers", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Double("width")
		table.Double("depth")
		table.Double("height")
		table.Integer("colors")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.ForeignID("printer_id").Nullable().Constrained().NullOnDelete()
	})
	if err != nil {
		return err
	}

	used, err := db.Table("users").Exists(ctx)
	if err != nil {
		return err
	}
	if used {
		statements := []string{
			`insert into printers (name, width, depth, height, colors, created_at, updated_at)
				values ('Bambu Lab A1 mini', 180, 180, 180, 1, current_timestamp, current_timestamp)`,
			`insert into printers (name, width, depth, height, colors, created_at, updated_at)
				values ('Snapmaker U1', 270, 270, 270, 4, current_timestamp, current_timestamp)`,
			`update prints set printer_id = (select id from printers where name = 'Bambu Lab A1 mini') where printer = 'a1-mini'`,
			`update prints set printer_id = (select id from printers where name = 'Snapmaker U1') where printer = 'u1'`,
		}
		for _, statement := range statements {
			if _, err := db.Exec(ctx, statement); err != nil {
				return err
			}
		}
	}

	return schema.Alter(ctx, "prints", func(table *schema.Blueprint) {
		table.DropColumn("printer")
	})
}
