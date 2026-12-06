package monitor

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Edit changes a site's name and URL. A new URL starts from scratch: what was
// known about the old one, its checks and any open incident, no longer applies.
func Edit(ctx context.Context, siteID int64, name, url string) (models.Site, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Site, error) {
		site, err := model.Query[models.Site]().WhereEq("id", siteID).LockForUpdate().Sole(ctx)
		if err != nil {
			return models.Site{}, err
		}

		if site.URL != url {
			site.Status = StatusUnknown
			site.LastCheckedAt, site.LastStatusCode, site.LastResponseMs = nil, nil, nil

			// Nobody recovered: the old URL's incidents are discarded.
			if err := discardIncidents(ctx, site.ID); err != nil {
				return models.Site{}, err
			}
			// Its checks would otherwise count as the new URL's availability.
			if _, err := db.Table("checks").Where("site_id", "=", site.ID).Delete(ctx); err != nil {
				return models.Site{}, err
			}
		}
		site.Name, site.URL = name, url

		if err := model.Save(ctx, &site); err != nil {
			return models.Site{}, err
		}

		return site, nil
	})
}
