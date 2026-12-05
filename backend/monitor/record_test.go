package monitor_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/monitor"
	"app/tests"
)

func TestRecordSavesTheCheckAndUpdatesTheSite(t *testing.T) {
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

	code := 200
	updated, err := monitor.Record(ctx, site.ID, monitor.Result{
		Up: true, StatusCode: &code, ResponseMs: 42, CheckedAt: time.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != monitor.StatusUp || updated.LastCheckedAt == nil {
		t.Errorf("after success: got %+v", updated)
	}
	client.AssertDatabaseHas("sites", db.Values{"id": site.ID, "status": "up", "last_status_code": 200, "last_response_ms": 42})

	reason := "timeout"
	_, err = monitor.Record(ctx, site.ID, monitor.Result{Error: &reason, ResponseMs: 10000, CheckedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	// The previous status code must not survive a check without a response.
	client.AssertDatabaseHas("sites", db.Values{"id": site.ID, "status": "down", "last_status_code": nil})
	client.AssertDatabaseHas("checks", db.Values{"site_id": site.ID, "error": "timeout", "status_code": nil})
	client.AssertDatabaseCount("checks", 2)
}

func TestRecordFailsForAMissingSite(t *testing.T) {
	client := tests.New(t)

	_, err := monitor.Record(client.Context(), 999, monitor.Result{CheckedAt: time.Now()})
	if err == nil {
		t.Fatal("expected an error")
	}
	client.AssertDatabaseCount("checks", 0)
}
