package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addAccessToUsersTable(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("access").Default("pending")
	})
	if err != nil {
		return err
	}

	// People who could already use the site keep their access...
	_, err = db.Exec(ctx, "update users set access = 'approved'")

	return err
}
