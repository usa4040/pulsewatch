package jobs

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type CheckMonitor struct {
	MonitorID int64 `json:"monitor_id"`
}

func (j CheckMonitor) Handle(ctx context.Context) error {
	monitor, err := model.Find[models.Monitor](ctx, j.MonitorID)
	if err != nil {
		return err
	}

	if monitor.Status == models.MonitorPaused {
		return nil
	}

	_, err = actions.RunCheck(ctx, &monitor)
	return err
}
