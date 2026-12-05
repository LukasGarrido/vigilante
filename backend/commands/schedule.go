package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/monitor"
	"app/workflows"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("sites:check").EveryMinute().WithoutOverlapping()

	s.Call("resend-alerts", func(ctx context.Context) error {
		return workflows.Resend(ctx, time.Now())
	}).EveryMinute().WithoutOverlapping()

	s.Call("prune-checks", func(ctx context.Context) error {
		_, err := monitor.Prune(ctx, time.Now())

		return err
	}).Daily()
}
