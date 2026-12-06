// Package agent receives what the agent running on a machine measures.
package agent

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/machines"
)

const maxBytes = 1 << 50

type Report struct {
	CpuPercent    float64 `json:"cpu_percent"`
	MemoryUsed    int64   `json:"memory_used"`
	MemoryTotal   int64   `json:"memory_total"`
	DiskUsed      int64   `json:"disk_used"`
	DiskTotal     int64   `json:"disk_total"`
	UptimeSeconds int64   `json:"uptime_seconds"`
	Hostname      string  `json:"hostname"`
	Platform      string  `json:"platform"`
	Cores         int     `json:"cores"`
}

func (f *Report) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CpuPercent, rule.Between(0, 100)),
		rule.Field(&f.MemoryUsed, rule.Between(0, maxBytes)),
		rule.Field(&f.MemoryTotal, rule.Between(0, maxBytes)),
		rule.Field(&f.DiskUsed, rule.Between(0, maxBytes)),
		rule.Field(&f.DiskTotal, rule.Between(0, maxBytes)),
		rule.Field(&f.UptimeSeconds, rule.Between(0, maxBytes)),
		rule.Field(&f.Hostname, rule.Max(255)),
		rule.Field(&f.Platform, rule.Max(64)),
		rule.Field(&f.Cores, rule.Between(0, 100000)),
	)
}

// Store records one report. The machine comes from its key, never from the body.
func Store(r *web.Request) *web.Response {
	machine, ok := machines.FromContext(r.Context())
	if !ok {
		return web.Abort(401)
	}

	form, err := r.Validate[Report]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MemoryUsed > form.MemoryTotal {
		return web.Invalid("memory_used", "No puede superar el total.")
	}
	if form.DiskUsed > form.DiskTotal {
		return web.Invalid("disk_used", "No puede superar el total.")
	}

	err = machines.Record(r, &machine, machines.Report(form), time.Now())
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
