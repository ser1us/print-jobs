package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Text("endpoint").Unique()
		table.String("p256dh")
		table.String("auth")
		table.Timestamps()

		table.Index("user_id")
	})
}
