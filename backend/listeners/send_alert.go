package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
)

// The email goes through the queue so it does not slow down the checks.

func AlertSiteDown(ctx context.Context, e events.SiteWentDown) error {
	_, err := queue.Dispatch(ctx, jobs.SendAlert{IncidentID: e.IncidentID})

	return err
}

func AlertSiteRecovered(ctx context.Context, e events.SiteRecovered) error {
	_, err := queue.Dispatch(ctx, jobs.SendAlert{IncidentID: e.IncidentID, Recovered: true})

	return err
}
