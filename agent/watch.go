package main

import (
	"errors"
	"fmt"
	"regexp"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/process"
)

const maxWatched = 10

// Only a name: letters, digits, dot, dash and underscore. It never carries a path or arguments.
var validName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)

// processReport is what is told about one watched name. The agent sends the name it was given,
// never the command line, the path or the user of the processes it finds.
type processReport struct {
	Name       string  `json:"name"`
	Running    bool    `json:"running"`
	Count      int     `json:"count"`
	CPUPercent float64 `json:"cpu_percent"`
	MemoryUsed uint64  `json:"memory_used"`
}

// watcher measures the processes whose name the owner chose on this machine.
type watcher struct {
	names []string
	procs map[int32]*process.Process
}

func newWatcher(list string) (*watcher, error) {
	w := &watcher{procs: map[int32]*process.Process{}}
	seen := map[string]bool{}
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if name == "" || seen[strings.ToLower(name)] {
			continue
		}
		if !validName.MatchString(name) {
			return nil, fmt.Errorf("nombre de proceso no válido: %q (solo letras, números, punto, guion y guion bajo; sin rutas ni argumentos)", name)
		}
		seen[strings.ToLower(name)] = true
		w.names = append(w.names, name)
	}
	if len(w.names) > maxWatched {
		return nil, errors.New("se pueden vigilar como mucho 10 procesos")
	}

	return w, nil
}

// matches compares ignoring case and, on Windows, the .exe suffix.
func matches(watched, actual string) bool {
	if runtime.GOOS == "windows" {
		watched = strings.TrimSuffix(strings.ToLower(watched), ".exe")
		actual = strings.TrimSuffix(strings.ToLower(actual), ".exe")
	}

	return strings.EqualFold(watched, actual)
}

// prime finds the processes and takes the first CPU reading, so the next one is the use since then.
func (w *watcher) prime() {
	if w == nil || len(w.names) == 0 {
		return
	}
	all, err := process.Processes()
	if err != nil {
		return
	}
	current := map[int32]*process.Process{}
	for _, p := range all {
		name, err := p.Name()
		if err != nil || !w.watches(name) {
			continue
		}
		if old, ok := w.procs[p.Pid]; ok {
			p = old
		} else {
			_, _ = p.Percent(0)
		}
		current[p.Pid] = p
	}
	w.procs = current
}

func (w *watcher) watches(actual string) bool {
	for _, name := range w.names {
		if matches(name, actual) {
			return true
		}
	}

	return false
}

// read returns one report per watched name, running or not.
func (w *watcher) read() []processReport {
	if w == nil || len(w.names) == 0 {
		return nil
	}
	cores, _ := cpu.Counts(true)
	cores = max(cores, 1)

	reports := make([]processReport, len(w.names))
	for i, name := range w.names {
		reports[i].Name = name
	}
	for _, p := range w.procs {
		actual, err := p.Name()
		if err != nil {
			continue
		}
		for i, name := range w.names {
			if !matches(name, actual) {
				continue
			}
			usage, _ := p.Percent(0)
			reports[i].Running = true
			reports[i].Count++
			reports[i].CPUPercent += usage / float64(cores)
			if info, err := p.MemoryInfo(); err == nil {
				reports[i].MemoryUsed += info.RSS
			}
		}
	}
	for i := range reports {
		reports[i].CPUPercent = min(max(reports[i].CPUPercent, 0), 100)
	}

	return reports
}
