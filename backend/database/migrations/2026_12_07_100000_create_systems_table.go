package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSystemsTable(ctx context.Context) error {
	err := schema.Create(ctx, "systems", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		// A system outlives its machine: disconnecting a server leaves the system without one.
		table.ForeignID("machine_id").Nullable().References("machines").NullOnDelete()
		table.Timestamps()

		table.Index("user_id")
	})
	if err != nil {
		return err
	}

	// A site belongs to at most one system, which is also left when the system is deleted.
	return schema.Alter(ctx, "sites", func(table *schema.Blueprint) {
		table.ForeignID("system_id").Nullable().References("systems").NullOnDelete()
	})
}
