package machines

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Report is what the agent sends. The time is the server's: the machine's clock is not trusted.
type Report struct {
	CpuPercent    float64
	MemoryUsed    int64
	MemoryTotal   int64
	DiskUsed      int64
	DiskTotal     int64
	UptimeSeconds int64
	Hostname      string
	Platform      string
	Cores         int
	Processes     []ProcessReport
}

// ProcessReport is one process the owner chose to watch, by the name they gave.
type ProcessReport struct {
	Name       string
	Running    bool
	Count      int
	CpuPercent float64
	MemoryUsed int64
}

// Record saves a report and notes that the machine was seen.
func Record(ctx context.Context, machine *models.Machine, report Report, now time.Time) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		metric := models.MachineMetric{
			MachineID:     machine.ID,
			CpuPercent:    report.CpuPercent,
			MemoryUsed:    report.MemoryUsed,
			MemoryTotal:   report.MemoryTotal,
			DiskUsed:      report.DiskUsed,
			DiskTotal:     report.DiskTotal,
			UptimeSeconds: report.UptimeSeconds,
			RecordedAt:    now.UTC(),
		}
		if err := model.Create(ctx, &metric); err != nil {
			return err
		}

		if err := replaceProcesses(ctx, machine.ID, report.Processes, metric.RecordedAt); err != nil {
			return err
		}

		machine.LastSeenAt = &metric.RecordedAt
		machine.Hostname = textOrNil(report.Hostname)
		machine.Platform = textOrNil(report.Platform)
		machine.Cores = report.coresOrNil()

		// Only these columns: the machine in hand may be older than the alert flags that a scheduled run has set since.
		_, err := db.Table("machines").WhereEq("id", machine.ID).Update(ctx, db.Values{
			"last_seen_at": machine.LastSeenAt,
			"hostname":     machine.Hostname,
			"platform":     machine.Platform,
			"cores":        machine.Cores,
		})

		return err
	})
}

// replaceProcesses keeps only the latest reading: what the agent no longer watches disappears.
func replaceProcesses(ctx context.Context, machineID int64, reports []ProcessReport, at time.Time) error {
	if _, err := db.Table("machine_processes").WhereEq("machine_id", machineID).Delete(ctx); err != nil {
		return err
	}
	for _, p := range reports {
		row := models.MachineProcess{
			MachineID: machineID, Name: p.Name, Running: p.Running, Count: p.Count,
			CpuPercent: p.CpuPercent, MemoryUsed: p.MemoryUsed, RecordedAt: at,
		}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}

	return nil
}

func textOrNil(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

func (r Report) coresOrNil() *int {
	if r.Cores <= 0 {
		return nil
	}

	return &r.Cores
}
