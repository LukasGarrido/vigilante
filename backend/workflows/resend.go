package workflows

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/models"
)

// Overdue is how long an alert may stay unsent before it is chased.
const Overdue = 10 * time.Minute

// Resend chases alerts that should have been sent: the process may have died
// between saving an incident and starting its run, or the run may have failed.
func Resend(ctx context.Context, now time.Time) error {
	before := now.Add(-Overdue).UTC()

	down, err := model.Query[models.Incident]().
		WhereNull("down_alerted_at").WhereNull("resolved_at").WhereNull("discarded_at").
		Where("started_at", "<", before).Get(ctx)
	if err != nil {
		return err
	}
	recovery, err := model.Query[models.Incident]().
		WhereNotNull("down_alerted_at").WhereNull("recovery_alerted_at").WhereNull("discarded_at").
		Where("resolved_at", "<", before).Get(ctx)
	if err != nil {
		return err
	}

	var failures []error
	for _, incident := range down {
		failures = append(failures, Start(ctx, incident.ID))
	}
	for _, incident := range recovery {
		// A run still waiting only needs to be woken.
		resumed, err := workflow.Resume(ctx, Recovered(incident.ID), true)
		if err == nil && resumed == workflow.ResumeNotFound {
			err = Start(ctx, incident.ID)
		}
		failures = append(failures, err)
	}

	return errors.Join(failures...)
}
