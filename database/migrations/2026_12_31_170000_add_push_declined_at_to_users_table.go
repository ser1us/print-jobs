package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPushDeclinedAtToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Timestamp("push_declined_at").Nullable()
	})
}
