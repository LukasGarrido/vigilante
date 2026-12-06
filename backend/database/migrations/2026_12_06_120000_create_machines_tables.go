package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMachinesTables(ctx context.Context) error {
	err := schema.Create(ctx, "machines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("name")
		table.String("key_hash").Unique()
		table.String("key_prefix")
		table.String("hostname").Nullable()
		table.String("platform").Nullable()
		table.Integer("cores").Nullable()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	// A user has one computer. The schema builder has no partial indexes.
	_, err = db.Exec(ctx, "create unique index machines_one_computer_per_user on machines (user_id) where kind = 'computer'")
	if err != nil {
		return err
	}

	return schema.Create(ctx, "machine_metrics", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("machine_id").Constrained().CascadeOnDelete()
		table.Double("cpu_percent")
		table.BigInteger("memory_used")
		table.BigInteger("memory_total")
		table.BigInteger("disk_used")
		table.BigInteger("disk_total")
		table.BigInteger("uptime_seconds")
		table.Timestamp("recorded_at")

		table.Index("machine_id", "recorded_at")
	})
}
