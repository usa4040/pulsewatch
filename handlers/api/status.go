package api

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func StatusIndex(r *web.Request) *web.Response {
	snapshot, err := actions.LoadPublicStatus(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"status":     snapshot.Status,
		"updated_at": snapshot.UpdatedAt,
		"summary":    snapshot.Summary,
		"monitors":   snapshot.Monitors,
	})
}

func MonitorShow(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	monitor, err := model.Query[models.Monitor]().
		WhereEq("slug", slug).
		WhereEq("is_public", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	checksMap, err := actions.LoadRecentChecksByMonitor(r, []int64{monitor.ID}, 20)
	if err != nil {
		return web.Fail(err)
	}
	checks := checksMap[monitor.ID]
	if checks == nil {
		checks = []models.CheckResult{}
	}

	return web.JSON(map[string]any{
		"monitor":       monitor,
		"metrics":       actions.ComputeMetrics(checks),
		"recent_checks": checks,
	})
}
