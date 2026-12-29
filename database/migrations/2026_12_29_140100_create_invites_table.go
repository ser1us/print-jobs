package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitesTable(ctx context.Context) error {
	return schema.Create(ctx, "invites", func(table *schema.Blueprint) {
		table.ID()
		table.String("email").Unique()
		table.Timestamps()
	})
}
