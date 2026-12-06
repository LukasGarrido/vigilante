package commands

import (
	"context"
	"time"

	"go.laravel.com/schedule"

	"app/machines"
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

	s.Call("machine-alerts", func(ctx context.Context) error {
		return machines.Alert(ctx, time.Now())
	}).EveryMinute().WithoutOverlapping()

	s.Call("prune-metrics", func(ctx context.Context) error {
		_, err := machines.Prune(ctx, time.Now())

		return err
	}).Daily()

	// Wake-ups are queued jobs: a crash or a cleared queue can strand a run.
	s.Command("workflow:recover").EveryFiveMinutes()
	s.Command("workflow:prune").Daily()
}
