package monitor

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

const (
	StatusUnknown = "unknown"
	StatusUp      = "up"
	StatusDown    = "down"
)

// Record saves a check and updates the site's current status. When the status
// changes it also opens or resolves the incident. All or nothing.
// It returns the updated site.
func Record(ctx context.Context, siteID int64, result Result) (models.Site, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Site, error) {
		// The lock keeps two checks of the same site from overwriting each other.
		site, err := model.Query[models.Site]().WhereEq("id", siteID).LockForUpdate().Sole(ctx)
		if err != nil {
			return models.Site{}, err
		}

		err = model.Create(ctx, &models.Check{
			SiteID:     site.ID,
			StatusCode: result.StatusCode,
			ResponseMs: result.ResponseMs,
			Error:      result.Error,
			CheckedAt:  result.CheckedAt,
		})
		if err != nil {
			return models.Site{}, err
		}

		previous := site.Status
		site.Status = StatusDown
		if result.Up {
			site.Status = StatusUp
		}
		site.LastCheckedAt = &result.CheckedAt
		site.LastStatusCode = result.StatusCode
		site.LastResponseMs = &result.ResponseMs

		if err := model.Save(ctx, &site); err != nil {
			return models.Site{}, err
		}

		// The broadcast waits for the commit.
		if err := event.Dispatch(ctx, events.SiteChecked{Site: site}); err != nil {
			return models.Site{}, err
		}

		switch {
		case site.Status == StatusDown && previous != StatusDown:
			err = openIncident(ctx, site.ID, result)
		case site.Status == StatusUp && previous == StatusDown:
			err = resolveIncident(ctx, site.ID, result)
		}
		if err != nil {
			return models.Site{}, err
		}

		return site, nil
	})
}
