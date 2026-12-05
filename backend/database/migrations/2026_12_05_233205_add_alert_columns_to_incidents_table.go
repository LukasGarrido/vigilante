package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAlertColumnsToIncidentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "incidents", func(table *schema.Blueprint) {
		table.Timestamp("down_alerted_at").Nullable()
		table.Timestamp("recovery_alerted_at").Nullable()
		table.Timestamp("discarded_at").Nullable()
		// The workflow's token comes from the incident's id.
		table.DropColumn("recovery_token")
	})
}
