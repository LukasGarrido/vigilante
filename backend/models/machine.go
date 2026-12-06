package models

import "time"

const (
	MachineComputer = "computer"
	MachineServer   = "server"
)

// Machine is a computer that reports its own health through the agent.
type Machine struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"-"`
	Kind       string     `json:"kind"`
	Name       string     `json:"name"`
	KeyHash    string     `json:"-"`
	KeyPrefix  string     `json:"key_prefix"`
	Hostname   *string    `json:"hostname"`
	Platform   *string    `json:"platform"`
	Cores      *int       `json:"cores"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	// When the user was told it stopped reporting, or that its disk is almost full. Nil once it is over.
	OfflineAlertedAt *time.Time `json:"-"`
	DiskAlertedAt    *time.Time `json:"-"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// MachineMetric is what the agent measured at one moment.
type MachineMetric struct {
	ID            int64     `json:"-"`
	MachineID     int64     `json:"-"`
	CpuPercent    float64   `json:"cpu_percent"`
	MemoryUsed    int64     `json:"memory_used"`
	MemoryTotal   int64     `json:"memory_total"`
	DiskUsed      int64     `json:"disk_used"`
	DiskTotal     int64     `json:"disk_total"`
	UptimeSeconds int64     `json:"uptime_seconds"`
	RecordedAt    time.Time `json:"recorded_at"`
}

// MachineProcess is the last reading of a process the owner chose to watch. It carries the name the
// owner gave, never a command line, a path or a user.
type MachineProcess struct {
	ID         int64     `json:"-"`
	MachineID  int64     `json:"-"`
	Name       string    `json:"name"`
	Running    bool      `json:"running"`
	Count      int       `json:"count"`
	CpuPercent float64   `json:"cpu_percent"`
	MemoryUsed int64     `json:"memory_used"`
	RecordedAt time.Time `json:"recorded_at"`
}
