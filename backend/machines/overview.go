package machines

import (
	"context"
	"math"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// staleAfter is how long without a report before a machine counts as offline.
const staleAfter = 2 * time.Minute

// Range is how far back a dashboard looks, and how coarse its steps are.
// The steps keep every range near 60 to 290 points, which is what a chart can show.
type Range struct {
	Name   string
	Window time.Duration
	Bucket time.Duration
}

func (r Range) buckets() int { return int(r.Window / r.Bucket) }

// Ranges are the ones a dashboard offers. The last cannot go past Retention.
var Ranges = []Range{
	{"1h", time.Hour, time.Minute},
	{"6h", 6 * time.Hour, 5 * time.Minute},
	{"24h", 24 * time.Hour, 5 * time.Minute},
	{"7d", Retention, time.Hour},
}

// Day is the range of the lists.
var Day = Ranges[2]

// ParseRange finds a range by name. An empty name is the day.
func ParseRange(name string) (Range, bool) {
	if name == "" {
		return Day, true
	}
	for _, r := range Ranges {
		if r.Name == name {
			return r, true
		}
	}

	return Range{}, false
}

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
	// Processes are the last reading of what the owner chose to watch. Empty when nothing is watched.
	Processes []models.MachineProcess `json:"processes"`
	Range     string                  `json:"range"`
	// BucketSeconds is how long each bucket lasts.
	BucketSeconds int `json:"bucket_seconds"`
	// Buckets covers the range, oldest first.
	Buckets []Bucket `json:"buckets"`
}

// Summarize is the last 24 hours.
func Summarize(ctx context.Context, machine models.Machine, now time.Time) (Overview, error) {
	return SummarizeRange(ctx, machine, now, Day)
}

func SummarizeRange(ctx context.Context, machine models.Machine, now time.Time, span Range) (Overview, error) {
	count := span.buckets()
	overview := Overview{
		Machine:       machine,
		Range:         span.Name,
		BucketSeconds: int(span.Bucket.Seconds()),
		Buckets:       make([]Bucket, count),
		Processes:     []models.MachineProcess{},
	}
	overview.Online = machine.LastSeenAt != nil && now.Sub(*machine.LastSeenAt) < staleAfter

	latest, err := model.Query[models.MachineMetric]().
		WhereEq("machine_id", machine.ID).OrderByDesc("recorded_at").Limit(1).Get(ctx)
	if err != nil {
		return Overview{}, err
	}
	if len(latest) > 0 {
		overview.Latest = &latest[0]
	}

	processes, err := model.Query[models.MachineProcess]().WhereEq("machine_id", machine.ID).OrderBy("name").Get(ctx)
	if err != nil {
		return Overview{}, err
	}
	overview.Processes = append(overview.Processes, processes...)

	type row struct {
		Bucket        int
		Samples       int
		CpuAvg        float64
		CpuMax        float64
		MemoryPercent float64
		DiskPercent   float64
	}
	since := now.Add(-span.Window).UTC()
	// Averaged by the database: a day holds thousands of reports.
	rows, err := db.Table("machine_metrics").
		SelectRaw("least(floor((extract(epoch from recorded_at) - ?) / ?)::int, ?) as bucket",
			since.Unix(), int(span.Bucket.Seconds()), count-1).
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
