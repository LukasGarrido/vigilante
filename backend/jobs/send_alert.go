package jobs

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

// SendAlert emails a site's owner that an incident started or ended.
type SendAlert struct {
	IncidentID int64
	Recovered  bool
}

func (SendAlert) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}}
}

func (j SendAlert) Handle(ctx context.Context) error {
	// Deleting a site deletes its incidents: then there is nothing to report.
	incidents, err := model.Query[models.Incident]().WhereEq("id", j.IncidentID).Get(ctx)
	if err != nil || len(incidents) == 0 {
		return err
	}
	incident := incidents[0]

	site, err := model.Find[models.Site](ctx, incident.SiteID)
	if err != nil {
		return err
	}
	owner, err := model.Find[models.User](ctx, site.UserID)
	if err != nil {
		return err
	}

	var alert mail.Mailable = mails.SiteDown{Site: site, Incident: incident}
	if j.Recovered {
		alert = mails.SiteRecovered{Site: site, Incident: incident}
	}

	return mail.To(owner).Send(ctx, alert)
}
