package machines

import (
	"context"
	"math"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	window     = 24 * time.Hour
	bucketSize = 5 * time.Minute
	buckets    = int(window / bucketSize)
	// staleAfter is how long without a report before a machine counts as offline.
	staleAfter = 2 * time.Minute
)

// Bucket sums up the reports of five minutes. The values are nil when there were none.
type Bucket struct {
	Samples       int      `json:"samples"`
	CpuAvg        *float64 `json:"cpu_avg"`
	CpuMax        *float64 `json:"cpu_max"`
	MemoryPercent *float64 `json:"memory_percent"`
	DiskPercent   *float64 `json:"disk_percent"`
}

// Overview is what the panel shows of a machine.
type Overview struct {
	Machine models.Machine        `json:"machine"`
	Online  bool                  `json:"online"`
	Latest  *models.MachineMetric `json:"latest"`
	// Buckets covers the last 24 hours, oldest first.
	Buckets []Bucket `json:"buckets"`
}

func Summarize(ctx context.Context, machine models.Machine, now time.Time) (Overview, error) {
	overview := Overview{Machine: machine, Buckets: make([]Bucket, buckets)}
	overview.Online = machine.LastSeenAt != nil && now.Sub(*machine.LastSeenAt) < staleAfter

	latest, err := model.Query[models.MachineMetric]().
		WhereEq("machine_id", machine.ID).OrderByDesc("recorded_at").Limit(1).Get(ctx)
	if err != nil {
		return Overview{}, err
	}
	if len(latest) > 0 {
		overview.Latest = &latest[0]
	}

	type row struct {
		Bucket        int
		Samples       int
		CpuAvg        float64
		CpuMax        float64
		MemoryPercent float64
		DiskPercent   float64
	}
	since := now.Add(-window).UTC()
	// Averaged by the database: a day holds thousands of reports.
	rows, err := db.Table("machine_metrics").
		SelectRaw("least(floor((extract(epoch from recorded_at) - ?) / ?)::int, ?) as bucket",
			since.Unix(), int(bucketSize.Seconds()), buckets-1).
		SelectRaw("count(*) as samples").
		SelectRaw("avg(cpu_percent) as cpu_avg").
		SelectRaw("max(cpu_percent) as cpu_max").
		SelectRaw("avg(memory_used::float8 / nullif(memory_total, 0) * 100) as memory_percent").
		SelectRaw("avg(disk_used::float8 / nullif(disk_total, 0) * 100) as disk_percent").
		WhereEq("machine_id", machine.ID).
		Where("recorded_at", ">=", since).
		GroupBy("bucket").
		Get[row](ctx)
	if err != nil {
		return Overview{}, err
	}
	for _, r := range rows {
		overview.Buckets[max(r.Bucket, 0)] = Bucket{
			Samples:       r.Samples,
			CpuAvg:        tenths(r.CpuAvg),
			CpuMax:        tenths(r.CpuMax),
			MemoryPercent: tenths(r.MemoryPercent),
			DiskPercent:   tenths(r.DiskPercent),
		}
	}

	return overview, nil
}

func tenths(value float64) *float64 {
	rounded := math.Round(value*10) / 10

	return &rounded
}
