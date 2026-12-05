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

func TestPruneDeletesOnlyOldChecks(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	site := models.Site{UserID: user.ID, Name: "Example", URL: "https://example.com"}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	for _, age := range []time.Duration{0, monitor.Retention - time.Hour, monitor.Retention + time.Hour} {
		check := models.Check{SiteID: site.ID, CheckedAt: now.Add(-age)}
		if err := model.Create(ctx, &check); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := monitor.Prune(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if deleted != 1 {
		t.Errorf("deleted %d checks, want 1", deleted)
	}
	client.AssertDatabaseCount("checks", 2)
}
