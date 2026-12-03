package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("check-due-monitors", func(ctx context.Context) error {
		_, err := actions.CheckDueMonitors(ctx)
		return err
	}).EveryMinute().WithoutOverlapping()

	s.Command("workflow:recover").EveryFiveMinutes()
	s.Command("workflow:prune").Daily()
}
