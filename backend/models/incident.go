package models

import "time"

type Incident struct {
	ID          int64      `json:"id"`
	SiteID      int64      `json:"site_id"`
	StartedAt   time.Time  `json:"started_at"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
	Reason      string     `json:"reason"`

	DownAlertedAt     *time.Time `json:"down_alerted_at"`
	RecoveryAlertedAt *time.Time `json:"recovery_alerted_at"`
	// DiscardedAt marks an incident that no longer applies: nothing to announce.
	DiscardedAt *time.Time `json:"discarded_at"`
}
