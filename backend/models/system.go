package models

import "time"

// System is something that runs on a machine and is watched from outside through sites.
type System struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Name      string    `json:"name"`
	MachineID *int64    `json:"machine_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
