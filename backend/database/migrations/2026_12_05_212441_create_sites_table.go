package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSitesTable(ctx context.Context) error {
	return schema.Create(ctx, "sites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("url")
		table.String("status").Default("unknown")
		table.Timestamp("last_checked_at").Nullable()
		table.Integer("last_status_code").Nullable()
		table.Integer("last_response_ms").Nullable()
		table.Timestamps()
	})
}
