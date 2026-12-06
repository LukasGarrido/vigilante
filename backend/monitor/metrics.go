package monitor

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	// checkInterval is how often the scheduler runs sites:check.
	checkInterval = time.Minute
	dayWindow     = 24 * time.Hour
	weekWindow    = Retention
)

// Period counts the checks of a stretch of time. Availability is successes over
// checks; checks under expected means part of it went unwatched.
type Period struct {
	Checks    int `json:"checks"`
	Successes int `json:"successes"`
	Expected  int `json:"expected"`
}

// Metrics says how reliable and how fast a site has been.
type Metrics struct {
	Day  Period `json:"day"`
	Week Period `json:"week"`
	// Outages and DowntimeSeconds cover the last 7 days.
	Outages         int `json:"outages"`
	DowntimeSeconds int `json:"downtime_seconds"`
	// P95ResponseMs covers the last 24 hours. Nil when nothing answered.
	P95ResponseMs *int `json:"p95_response_ms"`
	// CalmSince is when the last outage ended, or when the site was added if it
	// never had one. Nil while it is down or still unchecked.
	CalmSince *time.Time `json:"calm_since"`
}

// addMetrics fills the metrics of histories, found through index by site id.
func addMetrics(ctx context.Context, histories []SiteHistory, index map[int64]int, sites []models.Site, now time.Time) error {
	ids := make([]int64, len(sites))
	for i, site := range sites {
		ids[i] = site.ID
		histories[i].Metrics.Day.Expected = int(dayWindow / checkInterval)
		histories[i].Metrics.Week.Expected = int(weekWindow / checkInterval)
	}
	dayAgo, weekAgo := now.Add(-dayWindow).UTC(), now.Add(-weekWindow).UTC()

	if err := addChecks(ctx, histories, index, ids, dayAgo, weekAgo); err != nil {
		return err
	}

	return addOutages(ctx, histories, index, sites, ids, now, weekAgo)
}

func addChecks(ctx context.Context, histories []SiteHistory, index map[int64]int, ids []int64, dayAgo, weekAgo time.Time) error {
	type row struct {
		SiteID        int64
		WeekChecks    int
		WeekSuccesses int
		DayChecks     int
		DaySuccesses  int
		P95           *int
	}
	const success = "status_code between 200 and 399"
	rows, err := db.Table("checks").
		Select("site_id").
		SelectRaw("count(*) as week_checks").
		SelectRaw("count(*) filter (where "+success+") as week_successes").
		SelectRaw("count(*) filter (where checked_at >= ?) as day_checks", dayAgo).
		SelectRaw("count(*) filter (where checked_at >= ? and "+success+") as day_successes", dayAgo).
		SelectRaw("percentile_disc(0.95) within group (order by response_ms) "+
			"filter (where status_code is not null and checked_at >= ?) as p95", dayAgo).
		WhereIn("site_id", ids).
		Where("checked_at", ">=", weekAgo).
		GroupBy("site_id").
		Get[row](ctx)
	if err != nil {
		return err
	}

	for _, r := range rows {
		metrics := &histories[index[r.SiteID]].Metrics
		metrics.Day.Checks, metrics.Day.Successes = r.DayChecks, r.DaySuccesses
		metrics.Week.Checks, metrics.Week.Successes = r.WeekChecks, r.WeekSuccesses
		metrics.P95ResponseMs = r.P95
	}

	return nil
}

func addOutages(ctx context.Context, histories []SiteHistory, index map[int64]int, sites []models.Site, ids []int64, now, weekAgo time.Time) error {
	// Those that touched the last 7 days, even if they started before.
	incidents, err := model.Query[models.Incident]().
		WhereIn("site_id", ids).WhereNull("discarded_at").
		WhereGroup(func(q *model.Builder[models.Incident]) *model.Builder[models.Incident] {
			return q.WhereNull("resolved_at").OrWhereGt("resolved_at", weekAgo)
		}).
		Get(ctx)
	if err != nil {
		return err
	}

	type row struct {
		SiteID     int64
		ResolvedAt time.Time
	}
	rows, err := db.Table("incidents").
		Select("site_id").
		SelectRaw("max(resolved_at) as resolved_at").
		WhereIn("site_id", ids).
		WhereNull("discarded_at").
		WhereNotNull("resolved_at").
		GroupBy("site_id").
		Get[row](ctx)
	if err != nil {
		return err
	}

	for i, site := range sites {
		if site.LastCheckedAt != nil {
			histories[i].Metrics.CalmSince = &site.CreatedAt
		}
	}
	for _, r := range rows {
		if metrics := &histories[index[r.SiteID]].Metrics; metrics.CalmSince != nil {
			metrics.CalmSince = &r.ResolvedAt
		}
	}

	for _, incident := range incidents {
		metrics := &histories[index[incident.SiteID]].Metrics
		start, end := incident.StartedAt, now
		if incident.ResolvedAt != nil {
			end = *incident.ResolvedAt
		} else {
			metrics.CalmSince = nil
		}
		if start.Before(weekAgo) {
			start = weekAgo
		}
		metrics.Outages++
		metrics.DowntimeSeconds += max(int(end.Sub(start)/time.Second), 0)
	}

	return nil
}
