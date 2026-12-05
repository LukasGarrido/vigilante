package monitor

import (
	"context"
	"fmt"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// openIncident starts an outage. Call it inside the transaction that marks the
// site down: the event waits for the commit.
func openIncident(ctx context.Context, siteID int64, result Result) error {
	incident := models.Incident{SiteID: siteID, StartedAt: result.CheckedAt, Reason: reason(result)}
	if err := model.Create(ctx, &incident); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.SiteWentDown{IncidentID: incident.ID})
}

// resolveIncident closes the site's open incident, if it has one.
func resolveIncident(ctx context.Context, siteID int64, result Result) error {
	open, err := model.Query[models.Incident]().WhereEq("site_id", siteID).WhereNull("resolved_at").Get(ctx)
	if err != nil {
		return err
	}

	for _, incident := range open {
		incident.ResolvedAt = &result.CheckedAt
		if err := model.Save(ctx, &incident); err != nil {
			return err
		}
		if err := event.Dispatch(ctx, events.SiteRecovered{IncidentID: incident.ID}); err != nil {
			return err
		}
	}

	return nil
}

func reason(result Result) string {
	if result.Error != nil {
		return *result.Error
	}
	if result.StatusCode != nil {
		return fmt.Sprintf("status %d", *result.StatusCode)
	}

	return "unknown"
}
