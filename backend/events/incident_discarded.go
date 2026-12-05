package events

// IncidentDiscarded is dispatched when an open incident stops mattering: its
// site was deleted or now points somewhere else.
type IncidentDiscarded struct {
	IncidentID int64
}
