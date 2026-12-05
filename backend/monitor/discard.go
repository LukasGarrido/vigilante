package monitor

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// Delete removes a site and everything known about it.
func Delete(ctx context.Context, site *models.Site) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := discardIncidents(ctx, site.ID); err != nil {
			return err
		}

		return model.Delete(ctx, site)
	})
}

// discardIncidents closes, without announcing a recovery, the incidents that
// still have something to send. Call it inside a transaction.
func discardIncidents(ctx context.Context, siteID int64) error {
	pending, err := model.Query[models.Incident]().
		WhereEq("site_id", siteID).WhereNull("recovery_alerted_at").WhereNull("discarded_at").Get(ctx)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	for _, incident := range pending {
		incident.DiscardedAt = &now
		if incident.ResolvedAt == nil {
			incident.ResolvedAt = &now
		}
		if err := model.Save(ctx, &incident); err != nil {
			return err
		}
		if err := event.Dispatch(ctx, events.IncidentDiscarded{IncidentID: incident.ID}); err != nil {
			return err
		}
	}

	return nil
}
