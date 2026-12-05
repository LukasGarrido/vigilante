package workflows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/mails"
	"app/models"
	"app/monitor"
)

// Confirmation is how long a site must stay down before its owner is told.
const Confirmation = 2 * time.Minute

// Recovered is the token that wakes an incident's run: true when the site came
// back, false when the incident was discarded.
func Recovered(incidentID int64) workflow.Token[bool] {
	return workflow.Token[bool](fmt.Sprintf("incidents.%d.recovered", incidentID))
}

// Start follows an incident, unless a run is already doing so.
func Start(ctx context.Context, incidentID int64) error {
	// Claiming the token keeps a recovery that arrives before the wait.
	_, err := workflow.ClaimToken(Recovered(incidentID)).
		StartOnce(ctx, fmt.Sprintf("incidents.%d", incidentID), Incident{IncidentID: incidentID})
	if _, owned := errors.AsType[*workflow.TokenOwnedError](err); owned {
		return nil
	}

	return err
}

// Incident waits to confirm an outage, alerts the owner, and alerts again when
// the site recovers. What was already sent is read from the incident, so a new
// run can pick up where a failed one stopped.
type Incident struct {
	IncidentID int64 `json:"incident_id"`
}

type next string

const (
	nothing       next = "nothing"
	alertDown     next = "alert down"
	awaitRecovery next = "await recovery"
	alertRecovery next = "alert recovery"
)

func (w Incident) Handle(run *workflow.Run) error {
	if err := run.Sleep(Confirmation); err != nil {
		return err
	}

	action, err := run.Step("confirm", w.confirm)
	if err != nil || action == nothing {
		return err
	}
	if action == alertDown {
		if err := run.Do("alert down", w.alertDown); err != nil {
			return err
		}
	}
	if action != alertRecovery {
		recovered, err := run.WaitFor(Recovered(w.IncidentID))
		if err != nil || !recovered {
			return err
		}
	}

	return run.Do("alert recovery", w.alertRecovery)
}

// confirm checks the site again and decides what is left to do.
func (w Incident) confirm(ctx context.Context) (next, error) {
	incident, found, err := w.find(ctx)
	if err != nil || !found || incident.RecoveryAlertedAt != nil {
		return nothing, err
	}
	if incident.ResolvedAt != nil {
		// It recovered. Only worth telling if the outage was announced.
		if incident.DownAlertedAt != nil {
			return alertRecovery, nil
		}

		return nothing, nil
	}
	if incident.DownAlertedAt != nil {
		return awaitRecovery, nil
	}

	site, err := model.Find[models.Site](ctx, incident.SiteID)
	if err != nil {
		return nothing, err
	}
	client, err := monitor.ClientFor(ctx)
	if err != nil {
		return nothing, err
	}
	result := monitor.Probe(ctx, client, site.URL)
	if err := ctx.Err(); err != nil {
		return nothing, err
	}
	// Recorded like any check: a site that answers closes the incident.
	if _, err := monitor.Record(ctx, site.ID, result); err != nil {
		return nothing, err
	}

	// Read again: a scheduled check may have closed it meanwhile.
	incident, found, err = w.find(ctx)
	if err != nil || !found || incident.ResolvedAt != nil {
		return nothing, err
	}
	now := time.Now().UTC()
	incident.ConfirmedAt = &now

	return alertDown, model.Save(ctx, &incident)
}

func (w Incident) alertDown(ctx context.Context) error {
	return w.alert(ctx, func(site models.Site, incident *models.Incident, now time.Time) mail.Mailable {
		incident.DownAlertedAt = &now

		return mails.SiteDown{Site: site, Incident: *incident}
	})
}

func (w Incident) alertRecovery(ctx context.Context) error {
	return w.alert(ctx, func(site models.Site, incident *models.Incident, now time.Time) mail.Mailable {
		incident.RecoveryAlertedAt = &now

		return mails.SiteRecovered{Site: site, Incident: *incident}
	})
}

// alert emails the site's owner and then notes that it did. A crash in between
// sends it twice, which beats not sending it.
func (w Incident) alert(ctx context.Context, compose func(models.Site, *models.Incident, time.Time) mail.Mailable) error {
	incident, found, err := w.find(ctx)
	if err != nil || !found {
		return err
	}
	site, err := model.Find[models.Site](ctx, incident.SiteID)
	if err != nil {
		return err
	}
	owner, err := model.Find[models.User](ctx, site.UserID)
	if err != nil {
		return err
	}

	message := compose(site, &incident, time.Now().UTC())
	if err := mail.To(owner).Send(ctx, message); err != nil {
		return err
	}

	return model.Save(ctx, &incident)
}

// find reports false when the incident is gone or was discarded.
func (w Incident) find(ctx context.Context) (models.Incident, bool, error) {
	found, err := model.Query[models.Incident]().WhereEq("id", w.IncidentID).WhereNull("discarded_at").Get(ctx)
	if err != nil || len(found) == 0 {
		return models.Incident{}, false, err
	}

	return found[0], true, nil
}
