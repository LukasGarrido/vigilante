package models

import "time"

type Check struct {
	ID         int64     `json:"id"`
	SiteID     int64     `json:"site_id"`
	StatusCode *int      `json:"status_code"`
	ResponseMs int       `json:"response_ms"`
	Error      *string   `json:"error"`
	CheckedAt  time.Time `json:"checked_at"`
}
