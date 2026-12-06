package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAlertColumnsToMachinesTable(ctx context.Context) error {
	return schema.Alter(ctx, "machines", func(table *schema.Blueprint) {
		table.Timestamp("offline_alerted_at").Nullable()
		table.Timestamp("disk_alerted_at").Nullable()
	})
}
