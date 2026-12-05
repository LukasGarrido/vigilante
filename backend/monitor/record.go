package monitor

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	StatusUp   = "up"
	StatusDown = "down"
)

// Record saves a check and updates the site's current status, both or neither.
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

		return site, nil
	})
}
