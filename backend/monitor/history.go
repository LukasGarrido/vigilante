package monitor

import (
	"context"
	"math"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	historyWindow = 24 * time.Hour
	bucketSize    = 30 * time.Minute
	buckets       = int(historyWindow / bucketSize)
	recentOutages = 5
)

// Bucket sums up the checks of half an hour.
type Bucket struct {
	Checks    int `json:"checks"`
	Failures  int `json:"failures"`
	Responses int `json:"responses"`
	// AvgResponseMs is nil when nothing answered.
	AvgResponseMs *int `json:"avg_response_ms"`
}

type Outage struct {
	ID         int64      `json:"id"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
	Reason     string     `json:"reason"`
	Alerted    bool       `json:"alerted"`
}

// SiteHistory is what happened to one site lately.
type SiteHistory struct {
	SiteID int64 `json:"site_id"`
	// Buckets covers the last 24 hours, oldest first.
	Buckets []Bucket `json:"buckets"`
	// Outages holds the latest ones, newest first. The first may still be open.
	Outages []Outage `json:"outages"`
	Metrics Metrics  `json:"metrics"`
}

// History reports on the given sites. The caller picks sites the user owns.
func History(ctx context.Context, sites []models.Site, now time.Time) ([]SiteHistory, error) {
	histories := make([]SiteHistory, len(sites))
	index := make(map[int64]int, len(sites))
	ids := make([]int64, len(sites))
	for i, site := range sites {
		histories[i] = SiteHistory{SiteID: site.ID, Buckets: make([]Bucket, buckets), Outages: []Outage{}}
		index[site.ID], ids[i] = i, site.ID
	}
	if len(sites) == 0 {
		return histories, nil
	}

	type row struct {
		SiteID     int64
		Bucket     int
		Checks     int
		Failures   int
		Responses  int
		ResponseMs int64
	}
	since := now.Add(-historyWindow).UTC()
	// Summed by the database: a day holds 1440 checks per site.
	rows, err := db.Table("checks").
		Select("site_id").
		SelectRaw("least(floor((extract(epoch from checked_at) - ?) / ?)::int, ?) as bucket",
			since.Unix(), int(bucketSize.Seconds()), buckets-1).
		SelectRaw("count(*) as checks").
		SelectRaw("count(*) filter (where status_code is null or status_code not between 200 and 399) as failures").
		SelectRaw("count(status_code) as responses").
		SelectRaw("coalesce(sum(response_ms) filter (where status_code is not null), 0) as response_ms").
		WhereIn("site_id", ids).
		Where("checked_at", ">=", since).
		GroupBy("site_id", "bucket").
		Get[row](ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		bucket := Bucket{Checks: r.Checks, Failures: r.Failures, Responses: r.Responses}
		if r.Responses > 0 {
			average := int(math.Round(float64(r.ResponseMs) / float64(r.Responses)))
			bucket.AvgResponseMs = &average
		}
		histories[index[r.SiteID]].Buckets[max(r.Bucket, 0)] = bucket
	}

	for i, site := range sites {
		// Discarded ones belong to a URL the site no longer has.
		incidents, err := model.Query[models.Incident]().
			WhereEq("site_id", site.ID).WhereNull("discarded_at").
			OrderByDesc("started_at").Limit(recentOutages).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, incident := range incidents {
			histories[i].Outages = append(histories[i].Outages, Outage{
				ID:         incident.ID,
				StartedAt:  incident.StartedAt,
				ResolvedAt: incident.ResolvedAt,
				Reason:     incident.Reason,
				Alerted:    incident.DownAlertedAt != nil,
			})
		}
	}

	if err := addMetrics(ctx, histories, index, sites, now); err != nil {
		return nil, err
	}

	return histories, nil
}
