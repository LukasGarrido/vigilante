package events

// SiteWentDown is dispatched when a site fails its first check of an outage.
type SiteWentDown struct {
	IncidentID int64
}
