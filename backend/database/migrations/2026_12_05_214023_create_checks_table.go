package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createChecksTable(ctx context.Context) error {
	return schema.Create(ctx, "checks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("site_id").Constrained().CascadeOnDelete()
		table.Integer("status_code").Nullable()
		table.Integer("response_ms")
		table.Text("error").Nullable()
		table.Timestamp("checked_at")

		table.Index("site_id", "checked_at")
	})
}
