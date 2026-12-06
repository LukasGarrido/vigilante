package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The last reading of each process the owner chose to watch on a machine. There is no history:
// every report replaces the previous rows, so the table never grows.
func createMachineProcessesTable(ctx context.Context) error {
	return schema.Create(ctx, "machine_processes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("machine_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("running")
		table.Integer("count")
		table.Double("cpu_percent")
		table.BigInteger("memory_used")
		table.Timestamp("recorded_at")

		table.Unique("machine_id", "name")
	})
}
