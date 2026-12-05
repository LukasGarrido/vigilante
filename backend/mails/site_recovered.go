package mails

import (
	"fmt"
	"time"

	"go.laravel.com/mail"

	"app/models"
)

type SiteRecovered struct {
	Site     models.Site
	Incident models.Incident
}

func (m SiteRecovered) Build() mail.Message {
	var downtime time.Duration
	if m.Incident.ResolvedAt != nil {
		downtime = m.Incident.ResolvedAt.Sub(m.Incident.StartedAt).Round(time.Second)
	}

	return mail.Message{
		Subject: fmt.Sprintf("%s se recuperó", m.Site.Name),
		Text: fmt.Sprintf("%s (%s) volvió a responder.\n\nEstuvo caído: %s\n",
			m.Site.Name, m.Site.URL, downtime),
	}
}
