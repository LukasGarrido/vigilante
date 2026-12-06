package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/machines"
	"app/tests"
)

// A week of reports every 30 seconds is the most one machine can hold: 20,160 rows.
// The summary must stay quick with ten machines at that size, because the panel asks for it every 15 seconds.
func TestSummaryStaysFastWithAFullWeekOfReports(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)
	now := time.Now()

	var all []int64
	for i := range machines.MaxServers {
		machine, _, err := machines.ConnectServer(ctx, user.ID, "s")
		if err != nil {
			t.Fatal(err, i)
		}
		all = append(all, machine.ID)
		_, err = db.Exec(ctx, `insert into machine_metrics
			(machine_id, cpu_percent, memory_used, memory_total, disk_used, disk_total, uptime_seconds, recorded_at)
			select ?, random() * 100, 8, 16, 60, 100, 1000, ?::timestamptz - (g * interval '30 seconds')
			from generate_series(0, 20159) g`, machine.ID, now.UTC())
		if err != nil {
			t.Fatal(err)
		}
	}

	start := time.Now()
	for _, id := range all {
		machine, err := machines.Server(ctx, user.ID, id)
		if err != nil || machine == nil {
			t.Fatal(err)
		}
		overview, err := machines.Summarize(ctx, *machine, now)
		if err != nil {
			t.Fatal(err)
		}
		if got := overview.Buckets[len(overview.Buckets)-1].Samples; got == 0 {
			t.Fatal("the last bucket should hold reports")
		}
	}
	day := time.Since(start)

	// The longest range reads the whole week.
	start = time.Now()
	for _, id := range all {
		machine, _ := machines.Server(ctx, user.ID, id)
		week, err := machines.SummarizeRange(ctx, *machine, now, machines.Ranges[3])
		if err != nil {
			t.Fatal(err)
		}
		if len(week.Buckets) != 168 {
			t.Fatalf("%d buckets", len(week.Buckets))
		}
	}
	t.Logf("ten machines, 7 days: %s", time.Since(start))
	if time.Since(start) > 5*time.Second {
		t.Fatalf("the week took %s", time.Since(start))
	}
	start = time.Now().Add(-day)
	elapsed := time.Since(start)
	t.Logf("ten machines, 20,160 reports each: %s", elapsed)
	if elapsed > 3*time.Second {
		t.Fatalf("the summary took %s", elapsed)
	}

	start = time.Now()
	if n, err := machines.Prune(ctx, now.Add(8*24*time.Hour)); err != nil || n != int64(machines.MaxServers*20160) {
		t.Fatalf("pruned %d, err %v", n, err)
	}
	t.Logf("pruning 201,600 rows: %s", time.Since(start))
}
