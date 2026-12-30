package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommentReadsTable(ctx context.Context) error {
	return schema.Create(ctx, "comment_reads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("print_id").Constrained().CascadeOnDelete()
		table.BigInteger("last_comment_id")
		table.Timestamps()

		table.Unique("user_id", "print_id")
	})
}
