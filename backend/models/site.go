package models

import "time"

type Site struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	Name           string     `json:"name"`
	URL            string     `json:"url"`
	Status         string     `json:"status" db:",default"`
	LastCheckedAt  *time.Time `json:"last_checked_at"`
	LastStatusCode *int       `json:"last_status_code"`
	LastResponseMs *int       `json:"last_response_ms"`
	// The system the site belongs to, if any.
	SystemID  *int64    `json:"system_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
