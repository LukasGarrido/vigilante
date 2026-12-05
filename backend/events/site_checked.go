package events

import (
	"fmt"

	"go.laravel.com/broadcast"

	"app/models"
)

// SiteChecked sends a site's current state to its owner's browser.
type SiteChecked struct {
	Site models.Site `json:"site"`
}

func (e SiteChecked) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.Site.UserID))}
}
