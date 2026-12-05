package monitor

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// Retention is how long check history is kept.
const Retention = 7 * 24 * time.Hour

// Prune deletes checks older than Retention and returns how many.
func Prune(ctx context.Context, now time.Time) (int64, error) {
	return db.Table("checks").Where("checked_at", "<", now.Add(-Retention).UTC()).Delete(ctx)
}
