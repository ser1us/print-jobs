package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func dropSocialLoginFromUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.DropUnique("users_provider_provider_id_unique")
		table.DropColumn("provider", "provider_id")
	})
}
