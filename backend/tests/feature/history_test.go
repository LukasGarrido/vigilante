package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/models"
	"app/monitor"
	"app/tests"
)

func TestHistoryShowsOnlyTheOwnersSites(t *testing.T) {
	client := tests.New(t)
	workflowtest.New(client) // recording checks would start incident runs
	ctx := client.Context()
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	site := models.Site{UserID: owner.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	record := func(ago time.Duration, status, ms int) {
		t.Helper()
		result := monitor.Result{Up: status < 400, StatusCode: &status, ResponseMs: ms, CheckedAt: now.Add(-ago)}
		if _, err := monitor.Record(ctx, site.ID, result); err != nil {
			t.Fatal(err)
		}
	}
	record(25*time.Hour, 200, 999) // too old to count
	record(3*time.Hour, 200, 100)
	record(2*time.Minute, 503, 300)
	record(time.Minute, 200, 100)
	record(0, 500, 200)

	client.GetJSON("/api/history").AssertUnauthorized()
	client.ActingAs(&other).GetJSON("/api/history").AssertOK().AssertJSON([]any{})
	client.ActingAs(&owner).GetJSON("/api/history").AssertOK().
		AssertJSONPath("0.site_id", site.ID).
		AssertJSONCount("0.buckets", 48).
		AssertJSONPath("0.buckets.47.checks", 3).
		AssertJSONPath("0.buckets.47.failures", 2).
		AssertJSONPath("0.buckets.47.avg_response_ms", 200).
		AssertJSONPath("0.buckets.0.checks", 0).
		AssertJSONCount("0.outages", 2).
		AssertJSONPath("0.outages.0.reason", "status 500").
		AssertJSONPath("0.outages.0.resolved_at", nil).
		AssertJSONPath("0.outages.0.alerted", false).
		AssertJSONPath("0.outages.1.reason", "status 503").
		AssertJSONPath("0.metrics.day.checks", 4).
		AssertJSONPath("0.metrics.day.successes", 2).
		AssertJSONPath("0.metrics.day.expected", 1440).
		AssertJSONPath("0.metrics.week.checks", 5).
		AssertJSONPath("0.metrics.week.successes", 3).
		AssertJSONPath("0.metrics.week.expected", 10080).
		AssertJSONPath("0.metrics.p95_response_ms", 300).
		AssertJSONPath("0.metrics.outages", 2).
		AssertJSONPath("0.metrics.calm_since", nil) // still down
}

func TestHistoryOfASiteWithoutChecks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	site := models.Site{UserID: user.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(client.Context(), &site); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).GetJSON("/api/history").AssertOK().
		AssertJSONPath("0.metrics.day.checks", 0).
		AssertJSONPath("0.metrics.week.successes", 0).
		AssertJSONPath("0.metrics.outages", 0).
		AssertJSONPath("0.metrics.downtime_seconds", 0).
		AssertJSONPath("0.metrics.p95_response_ms", nil).
		AssertJSONPath("0.metrics.calm_since", nil)
}

func TestHistoryForgetsTheOutagesOfAnOldURL(t *testing.T) {
	client := tests.New(t)
	workflowtest.New(client)
	ctx := client.Context()
	user := client.Create(factories.User)
	site := models.Site{UserID: user.ID, Name: "a", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	if _, err := monitor.Record(ctx, site.ID, monitor.Result{CheckedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if _, err := monitor.Edit(ctx, site.ID, "a", "https://example.org"); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).GetJSON("/api/history").AssertOK().AssertJSONCount("0.outages", 0)
}
