package monitor_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/mails"
	"app/monitor"
	"app/tests"
)

func TestOneEmailPerStatusChange(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	site := createSites(t, ctx, "https://example.com")[0]
	emails := mailtest.New(client)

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
	emails.AssertNothingSent()

	record(false)
	record(false)
	emails.AssertSentTimes[mails.SiteDown](1)
	emails.AssertSent(func(m mails.SiteDown, email *mail.Email) bool {
		return m.Site.ID == site.ID && m.Incident.Reason == "timeout" && len(email.To) == 1
	})
	client.AssertDatabaseCount("incidents", 1)
	client.AssertDatabaseHas("incidents", db.Values{"site_id": site.ID, "resolved_at": nil})

	record(true)
	record(true)
	emails.AssertSentTimes[mails.SiteRecovered](1)
	emails.AssertSentTimes[mails.SiteDown](1)
	client.AssertDatabaseMissing("incidents", db.Values{"resolved_at": nil})

	record(false) // a second outage is a new incident
	emails.AssertSentTimes[mails.SiteDown](2)
	client.AssertDatabaseCount("incidents", 2)
}

func TestANewSiteThatIsDownAlerts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	site := createSites(t, ctx, "https://example.com")[0]
	emails := mailtest.New(client)

	code := 500
	if _, err := monitor.Record(ctx, site.ID, monitor.Result{StatusCode: &code, CheckedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}

	emails.AssertSentTimes[mails.SiteDown](1)
	client.AssertDatabaseHas("incidents", db.Values{"reason": "status 500"})
}
