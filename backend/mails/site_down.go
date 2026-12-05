package mails

import (
	"fmt"
	"time"

	"go.laravel.com/mail"

	"app/models"
)

type SiteDown struct {
	Site     models.Site
	Incident models.Incident
}

func (m SiteDown) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s está caído", m.Site.Name),
		Text: fmt.Sprintf("%s (%s) dejó de responder.\n\nDesde: %s\nMotivo: %s\n",
			m.Site.Name, m.Site.URL, m.Incident.StartedAt.UTC().Format(time.RFC1123), m.Incident.Reason),
	}
}
