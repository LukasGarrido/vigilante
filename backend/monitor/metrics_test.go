package monitor_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/monitor"
	"app/tests"
)

func TestHistoryCountsTheDowntimeOfTheLastWeek(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	site := models.Site{UserID: user.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	checked := now
	site.LastCheckedAt = &checked

	week := 7 * 24 * time.Hour
	outage := func(started, resolved time.Duration, discarded bool) {
		t.Helper()
		end := now.Add(-resolved)
		incident := models.Incident{SiteID: site.ID, StartedAt: now.Add(-started), ResolvedAt: &end, Reason: "timeout"}
		if discarded {
			incident.DiscardedAt = &end
		}
		if err := model.Create(ctx, &incident); err != nil {
			t.Fatal(err)
		}
	}
	outage(week+3*time.Hour, week+2*time.Hour, false)  // over before the week
	outage(week+time.Hour, week-10*time.Minute, false) // only 10 minutes inside
	outage(2*time.Hour, 2*time.Hour-5*time.Minute, false)
	outage(time.Hour, 30*time.Minute, true) // the old URL's

	histories, err := monitor.History(ctx, []models.Site{site}, now)
	if err != nil {
		t.Fatal(err)
	}
	metrics := histories[0].Metrics
	if metrics.Outages != 2 || metrics.DowntimeSeconds != 15*60 {
		t.Errorf("got %d outages, %d seconds", metrics.Outages, metrics.DowntimeSeconds)
	}
	if want := now.Add(-2*time.Hour + 5*time.Minute); metrics.CalmSince == nil || !metrics.CalmSince.Equal(want) {
		t.Errorf("calm since %v, want %v", metrics.CalmSince, want)
	}
}
