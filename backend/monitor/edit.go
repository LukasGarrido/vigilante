package monitor

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Edit changes a site's name and URL. A new URL starts from scratch: what was
// known about the old one, including an open incident, no longer applies.
func Edit(ctx context.Context, siteID int64, name, url string) (models.Site, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Site, error) {
		site, err := model.Query[models.Site]().WhereEq("id", siteID).LockForUpdate().Sole(ctx)
		if err != nil {
			return models.Site{}, err
		}

		if site.URL != url {
			site.Status = StatusUnknown
			site.LastCheckedAt, site.LastStatusCode, site.LastResponseMs = nil, nil, nil

			// Closed without events: nobody recovered.
			_, err = db.Table("incidents").WhereEq("site_id", site.ID).WhereNull("resolved_at").
				Update(ctx, db.Values{"resolved_at": time.Now().UTC()})
			if err != nil {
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
