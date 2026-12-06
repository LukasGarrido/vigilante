package feature_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/machines"
	"app/mails"
	"app/models"
	"app/tests"
)

func reportAt(t *testing.T, ctx context.Context, machine *models.Machine, at time.Time, diskUsed int64) {
	t.Helper()
	data := machines.Report{MemoryTotal: 10, DiskUsed: diskUsed, DiskTotal: 100}
	if err := machines.Record(ctx, machine, data, at); err != nil {
		t.Fatal(err)
	}
}

func TestMachineThatGoesQuietIsReportedOnceAndWhenItReturns(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ctx := client.Context()
	user := client.Create(factories.User)
	machine, _, err := machines.ConnectComputer(ctx, user.ID, "Mi PC")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	reportAt(t, ctx, &machine, now.Add(-time.Minute), 10)
	_ = machines.Alert(ctx, now)
	emails.AssertNothingSent()

	later := now.Add(machines.OfflineAfter)
	for range 3 {
		if err := machines.Alert(ctx, later); err != nil {
			t.Fatal(err)
		}
	}
	emails.AssertSentTimes[mails.MachineOffline](1)

	reportAt(t, ctx, &machine, later, 10)
	for range 2 {
		if err := machines.Alert(ctx, later.Add(10*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	emails.AssertSentTimes[mails.MachineBack](1)
	emails.AssertSentTimes[mails.MachineOffline](1)
}

func TestMachineThatNeverReportedIsNotAlerted(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ctx := client.Context()
	user := client.Create(factories.User)
	if _, _, err := machines.ConnectComputer(ctx, user.ID, "Mi PC"); err != nil {
		t.Fatal(err)
	}

	if err := machines.Alert(ctx, time.Now().Add(24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	emails.AssertNothingSent()
}

func TestAlmostFullDiskIsReportedOnceUntilItClearsBelowTheRelief(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	ctx := client.Context()
	user := client.Create(factories.User)
	machine, _, err := machines.ConnectComputer(ctx, user.ID, "Mi PC")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	step := func(used int64) {
		t.Helper()
		now = now.Add(30 * time.Second)
		reportAt(t, ctx, &machine, now, used)
		if err := machines.Alert(ctx, now); err != nil {
			t.Fatal(err)
		}
	}
	step(91)
	step(95)
	emails.AssertSentTimes[mails.DiskAlmostFull](1)

	step(88) // between the limit and the relief: still the same alert
	step(91)
	emails.AssertSentTimes[mails.DiskAlmostFull](1)

	step(80) // clears
	step(92)
	emails.AssertSentTimes[mails.DiskAlmostFull](2)

	saved, _ := model.Find[models.Machine](ctx, machine.ID)
	if saved.DiskAlertedAt == nil {
		t.Fatal("the alert should be noted")
	}
}
