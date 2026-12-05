package monitor_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/workflowtest"

	"app/monitor"
	"app/tests"
	"app/workflows"
)

func TestOneIncidentAndOneRunPerOutage(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	site := createSites(t, ctx, "https://example.com")[0]
	started := workflowtest.New(client)

	record := func(up bool) {
		t.Helper()
		result := monitor.Result{Up: up, CheckedAt: time.Now()}
		if !up {
			reason := "timeout"
			result.Error = &reason
		}
		if _, err := monitor.Record(ctx, site.ID, result); err != nil {
			t.Fatal(err)
		}
	}

	record(true) // unknown to up says nothing
	started.AssertNothingStarted()

	record(false)
	record(false)
	started.AssertStartedTimes[workflows.Incident](1)
	client.AssertDatabaseCount("incidents", 1)
	client.AssertDatabaseHas("incidents", db.Values{"site_id": site.ID, "resolved_at": nil, "reason": "timeout"})

	record(true)
	client.AssertDatabaseMissing("incidents", db.Values{"resolved_at": nil})

	record(false) // a second outage is a new incident
	started.AssertStartedTimes[workflows.Incident](2)
	client.AssertDatabaseCount("incidents", 2)
}
