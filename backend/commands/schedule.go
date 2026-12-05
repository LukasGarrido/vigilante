package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/monitor"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("sites:check").EveryMinute().WithoutOverlapping()

	s.Call("prune-checks", func(ctx context.Context) error {
		_, err := monitor.Prune(ctx, time.Now())

		return err
	}).Daily()
}
