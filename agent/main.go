// Command agent measures the machine it runs on and sends the numbers to vigilante.
// It only sends: it opens no port and runs no order.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

type report struct {
	CPUPercent    float64 `json:"cpu_percent"`
	MemoryUsed    uint64  `json:"memory_used"`
	MemoryTotal   uint64  `json:"memory_total"`
	DiskUsed      uint64  `json:"disk_used"`
	DiskTotal     uint64  `json:"disk_total"`
	UptimeSeconds uint64  `json:"uptime_seconds"`
	Hostname      string  `json:"hostname"`
	Platform      string  `json:"platform"`
	Cores         int     `json:"cores"`

	Processes []processReport `json:"processes,omitempty"`
}

func main() {
	server := flag.String("url", os.Getenv("VIGILANTE_URL"), "vigilante address, e.g. https://vigilante.example.com")
	every := flag.Duration("every", 30*time.Second, "time between reports")
	once := flag.Bool("once", false, "measure, print and exit without sending")
	watch := flag.String("watch", os.Getenv("VIGILANTE_WATCH"), "names of the processes to watch, e.g. nginx,postgres (names only: no paths or arguments)")
	flag.Parse()
	key := os.Getenv("VIGILANTE_KEY")

	watched, err := newWatcher(*watch)
	if err != nil {
		log.Fatal(err)
	}

	if *once {
		data, err := measure(watched)
		if err != nil {
			log.Fatal(err)
		}
		out, _ := json.MarshalIndent(data, "", "  ")
		fmt.Println(string(out))

		return
	}

	endpoint, err := endpointFor(*server)
	if err != nil {
		log.Fatal(err)
	}
	if key == "" {
		log.Fatal("falta la clave: defínela en la variable de entorno VIGILANTE_KEY")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	client := &http.Client{Timeout: 15 * time.Second}
	log.Printf("enviando a %s cada %s", endpoint.Host, *every)
	for {
		if err := send(ctx, client, endpoint, key, watched); err != nil {
			log.Printf("no se pudo enviar: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(*every):
		}
	}
}

// endpointFor requires HTTPS, except toward this very machine, so the key never travels in the clear.
func endpointFor(server string) (*url.URL, error) {
	base, err := url.Parse(server)
	if err != nil || base.Host == "" {
		return nil, errors.New("falta la dirección: usa -url o VIGILANTE_URL")
	}
	switch base.Scheme {
	case "https":
	case "http":
		if !isLocal(base.Hostname()) {
			return nil, errors.New("fuera de este equipo la dirección debe ser https")
		}
	default:
		return nil, errors.New("la dirección debe empezar por https://")
	}

	return base.JoinPath("/api/agent/metrics"), nil
}

func isLocal(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

func send(ctx context.Context, client *http.Client, endpoint *url.URL, key string, watched *watcher) error {
	data, err := measure(watched)
	if err != nil {
		return err
	}
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		return fmt.Errorf("vigilante respondió %s", res.Status)
	}

	return nil
}

func measure(watched *watcher) (report, error) {
	watched.prime()
	// Blocks for a second: CPU use is a difference between two readings.
	cpuPercent, err := cpu.Percent(time.Second, false)
	if err != nil || len(cpuPercent) == 0 {
		return report{}, fmt.Errorf("cpu: %w", err)
	}
	memory, err := mem.VirtualMemory()
	if err != nil {
		return report{}, fmt.Errorf("memoria: %w", err)
	}
	disk, err := disk.Usage(systemDisk())
	if err != nil {
		return report{}, fmt.Errorf("disco: %w", err)
	}
	info, err := host.Info()
	if err != nil {
		return report{}, fmt.Errorf("equipo: %w", err)
	}
	cores, _ := cpu.Counts(true)

	return report{
		CPUPercent:    min(max(cpuPercent[0], 0), 100),
		MemoryUsed:    memory.Used,
		MemoryTotal:   memory.Total,
		DiskUsed:      disk.Used,
		DiskTotal:     disk.Total,
		UptimeSeconds: info.Uptime,
		Hostname:      info.Hostname,
		Platform:      runtime.GOOS,
		Cores:         cores,
		Processes:     watched.read(),
	}, nil
}

func systemDisk() string {
	if runtime.GOOS == "windows" {
		if drive := os.Getenv("SystemDrive"); drive != "" {
			return drive + `\`
		}

		return `C:\`
	}

	return "/"
}
