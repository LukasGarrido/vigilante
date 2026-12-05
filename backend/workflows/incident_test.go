package workflows_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/workflow"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/monitor"
	"app/tests"
	"app/workflows"
)

type outage struct {
	t        *testing.T
	client   *laraveltest.Client
	ctx      context.Context
	emails   *mailtest.Fake
	up       *atomic.Bool
	site     models.Site
	incident models.Incident
}

// newOutage saves a site that has just gone down, without dispatching events, so
// each test drives its own run.
func newOutage(t *testing.T) outage {
	t.Helper()
	up := &atomic.Bool{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if !up.Load() {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)

	client := tests.New(t, laraveltest.Env(map[string]string{"MONITOR_ALLOWED_HOSTS": server.Listener.Addr().String()}))
	ctx := client.Context()
	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	site := models.Site{UserID: user.ID, Name: "Example", URL: server.URL, Status: monitor.StatusDown}
	if err := model.Create(ctx, &site); err != nil {
		t.Fatal(err)
	}
	incident := models.Incident{SiteID: site.ID, StartedAt: time.Now().UTC(), Reason: "status 500"}
	if err := model.Create(ctx, &incident); err != nil {
		t.Fatal(err)
	}

	return outage{t: t, client: client, ctx: ctx, emails: mailtest.New(client), up: up, site: site, incident: incident}
}

func (o outage) start() *workflowtest.Run {
	return workflowtest.Start(o.client, workflows.Incident{IncidentID: o.incident.ID},
		workflowtest.ClaimToken(workflows.Recovered(o.incident.ID)))
}

// recover is what sites:check does once the site answers again.
func (o outage) recover() {
	o.t.Helper()
	o.up.Store(true)
	if _, err := monitor.Record(o.ctx, o.site.ID, monitor.Result{Up: true, CheckedAt: time.Now()}); err != nil {
		o.t.Fatal(err)
	}
}

func (o outage) wait(run *workflowtest.Run) *workflowtest.Run {
	o.client.Travel(workflows.Confirmation)

	return run.Advance()
}

func (o outage) assertEmails(down, recovered int) {
	o.t.Helper()
	o.emails.AssertSentTimes[mails.SiteDown](down)
	o.emails.AssertSentTimes[mails.SiteRecovered](recovered)
}

func TestALongOutageSendsBothEmails(t *testing.T) {
	o := newOutage(t)
	run := o.start().AssertSleeping()
	o.assertEmails(0, 0)

	o.wait(run).AssertWaitingFor(workflows.Recovered(o.incident.ID))
	o.assertEmails(1, 0)
	// Advancing again, as after a worker restart, repeats nothing.
	run.Advance()
	o.assertEmails(1, 0)

	o.recover()
	run.Advance().AssertCompleted()
	o.assertEmails(1, 1)
}

func TestAShortOutageSendsNothing(t *testing.T) {
	o := newOutage(t)
	run := o.start()

	o.recover()
	o.wait(run).AssertCompleted()

	o.assertEmails(0, 0)
}

func TestASiteThatAnswersTheSecondCheckSendsNothing(t *testing.T) {
	o := newOutage(t)
	run := o.start()

	o.up.Store(true) // no scheduled check has noticed yet
	o.wait(run).AssertCompleted()

	o.assertEmails(0, 0)
	o.client.AssertDatabaseCount("checks", 1)
}

func TestARecoveryBeforeTheWaitIsKept(t *testing.T) {
	o := newOutage(t)
	run := o.start()
	resumed, err := workflow.Resume(o.ctx, workflows.Recovered(o.incident.ID), true)
	if err != nil || resumed != workflow.ResumeDelivered {
		t.Fatalf("resume = %s, %v", resumed, err)
	}

	o.wait(run).AssertCompleted()

	o.assertEmails(1, 1)
}

func TestDeletingTheSiteEndsTheRunQuietly(t *testing.T) {
	o := newOutage(t)
	run := o.wait(o.start())

	if err := monitor.Delete(o.ctx, &o.site); err != nil {
		t.Fatal(err)
	}
	run.Advance().AssertCompleted()

	o.assertEmails(1, 0)
}

func TestChangingTheURLEndsTheRunQuietly(t *testing.T) {
	o := newOutage(t)
	run := o.wait(o.start())

	if _, err := monitor.Edit(o.ctx, o.site.ID, "Example", "https://example.org"); err != nil {
		t.Fatal(err)
	}
	run.Advance().AssertCompleted()

	o.assertEmails(1, 0)
}

func TestANewRunSendsOnlyTheMissingRecovery(t *testing.T) {
	o := newOutage(t)
	sent := time.Now().UTC()
	o.incident.DownAlertedAt, o.incident.ResolvedAt = &sent, &sent
	if err := model.Save(o.ctx, &o.incident); err != nil {
		t.Fatal(err)
	}

	o.wait(o.start()).AssertCompleted()

	o.assertEmails(0, 1)
}
