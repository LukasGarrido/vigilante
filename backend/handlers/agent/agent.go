// Package agent receives what the agent running on a machine measures.
package agent

import (
	"regexp"
	"strconv"
	"strings"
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

	Processes []Process `json:"processes"`
}

// Process is a watched process, by the name the owner gave it.
type Process struct {
	Name       string  `json:"name"`
	Running    bool    `json:"running"`
	Count      int     `json:"count"`
	CpuPercent float64 `json:"cpu_percent"`
	MemoryUsed int64   `json:"memory_used"`
}

// maxProcesses and processName mirror what the agent accepts: a name, never a path or arguments.
const maxProcesses = 10

var processName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)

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

	processes, invalid := checkProcesses(form.Processes)
	if invalid != nil {
		return invalid
	}

	report := machines.Report{
		CpuPercent: form.CpuPercent, MemoryUsed: form.MemoryUsed, MemoryTotal: form.MemoryTotal,
		DiskUsed: form.DiskUsed, DiskTotal: form.DiskTotal, UptimeSeconds: form.UptimeSeconds,
		Hostname: form.Hostname, Platform: form.Platform, Cores: form.Cores, Processes: processes,
	}
	err = machines.Record(r, &machine, report, time.Now())
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// checkProcesses refuses anything but a few plain names with sane numbers, so the table cannot be
// filled with arbitrary text (a command line, a path) by a leaked key.
func checkProcesses(list []Process) ([]machines.ProcessReport, *web.Response) {
	if len(list) > maxProcesses {
		return nil, web.Invalid("processes", "Son demasiados procesos.")
	}
	seen := map[string]bool{}
	reports := make([]machines.ProcessReport, len(list))
	for i, p := range list {
		field := "processes." + strconv.Itoa(i)
		switch {
		case !processName.MatchString(p.Name):
			return nil, web.Invalid(field+".name", "Debe ser solo un nombre, sin rutas ni argumentos.")
		case seen[strings.ToLower(p.Name)]:
			return nil, web.Invalid(field+".name", "Está repetido.")
		case p.CpuPercent < 0 || p.CpuPercent > 100:
			return nil, web.Invalid(field+".cpu_percent", "Debe estar entre 0 y 100.")
		case p.MemoryUsed < 0 || p.MemoryUsed > maxBytes:
			return nil, web.Invalid(field+".memory_used", "Fuera de rango.")
		case p.Count < 0 || p.Count > 100000:
			return nil, web.Invalid(field+".count", "Fuera de rango.")
		}
		seen[strings.ToLower(p.Name)] = true
		reports[i] = machines.ProcessReport{Name: p.Name, Running: p.Running && p.Count > 0, Count: p.Count, CpuPercent: p.CpuPercent, MemoryUsed: p.MemoryUsed}
	}

	return reports, nil
}
