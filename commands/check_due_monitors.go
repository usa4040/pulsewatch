package commands

import (
	"context"

	"go.laravel.com/console"

	"app/actions"
)

type CheckDueMonitors struct{}

func (*CheckDueMonitors) Name() string        { return "monitors:check-due" }
func (*CheckDueMonitors) Description() string { return "Probe all due monitors concurrently" }

func (*CheckDueMonitors) Run(ctx context.Context, c *console.Console) error {
	checked, err := actions.CheckDueMonitors(ctx)
	if err != nil {
		return err
	}

	c.Successf("Checked %d due monitor(s).", checked)
	return nil
}
