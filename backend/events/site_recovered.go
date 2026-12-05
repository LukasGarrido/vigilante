package events

// SiteRecovered is dispatched when a site with an open incident responds again.
type SiteRecovered struct {
	IncidentID int64
}
