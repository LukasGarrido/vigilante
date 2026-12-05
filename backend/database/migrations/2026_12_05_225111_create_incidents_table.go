package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createIncidentsTable(ctx context.Context) error {
	err := schema.Create(ctx, "incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("site_id").Constrained().CascadeOnDelete()
		table.Timestamp("started_at")
		table.Timestamp("confirmed_at").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Text("reason")
		table.String("recovery_token").Nullable()
	})
	if err != nil {
		return err
	}

	// A site has at most one open incident. The schema builder has no partial indexes.
	_, err = db.Exec(ctx, "create unique index incidents_open_site_unique on incidents (site_id) where resolved_at is null")

	return err
}
