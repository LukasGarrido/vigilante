package workflows_test

import (
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/models"
	"app/workflows"
)

func TestResendStartsTheRunThatNeverStarted(t *testing.T) {
	o := newOutage(t)
	started := workflowtest.New(o.client)

	if err := workflows.Resend(o.ctx, time.Now()); err != nil {
		t.Fatal(err)
	}
	started.AssertNothingStarted() // too recent to chase

	if err := workflows.Resend(o.ctx, time.Now().Add(workflows.Overdue+time.Minute)); err != nil {
		t.Fatal(err)
	}
	started.AssertStartedTimes[workflows.Incident](1)
}

func TestResendWakesARunThatMissedTheRecovery(t *testing.T) {
	o := newOutage(t)
	run := o.wait(o.start())

	// Closed without its event, as if the process had died right after saving.
	incidents, err := model.Query[models.Incident]().Get(o.ctx)
	if err != nil {
		t.Fatal(err)
	}
	resolved := time.Now().UTC()
	incidents[0].ResolvedAt = &resolved
	if err := model.Save(o.ctx, &incidents[0]); err != nil {
		t.Fatal(err)
	}

	if err := workflows.Resend(o.ctx, time.Now().Add(workflows.Overdue+time.Minute)); err != nil {
		t.Fatal(err)
	}
	run.Advance().AssertCompleted()

	o.assertEmails(1, 1)
}
