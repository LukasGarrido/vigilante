package listeners

import (
	"context"

	"go.laravel.com/workflow"

	"app/events"
	"app/workflows"
)

func FollowIncident(ctx context.Context, e events.SiteWentDown) error {
	return workflows.Start(ctx, e.IncidentID)
}

func ReportRecovery(ctx context.Context, e events.SiteRecovered) error {
	_, err := workflow.Resume(ctx, workflows.Recovered(e.IncidentID), true)

	return err
}

func StopFollowing(ctx context.Context, e events.IncidentDiscarded) error {
	_, err := workflow.Resume(ctx, workflows.Recovered(e.IncidentID), false)

	return err
}
