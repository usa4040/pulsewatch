package dashboard

import (
	"context"
	"math"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Filters struct {
	Search string `json:"search"`
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	filteredMonitors, allMonitors, err := task.Both(r,
		func(ctx context.Context) ([]models.Monitor, error) {
			q := model.Query[models.Monitor]().WhereEq("user_id", user.ID)
			if search := strings.TrimSpace(filters.Search); search != "" {
				like := "%" + search + "%"
				q = q.WhereGroup(func(b *model.Builder[models.Monitor]) *model.Builder[models.Monitor] {
					return b.WhereLike("name", like, false).OrWhereLike("url", like, false)
				})
			}
			if filters.Status != "" && filters.Status != "all" {
				q = q.WhereEq("status", filters.Status)
			}
			return q.OrderBy("id").Get(ctx)
		},
		func(ctx context.Context) ([]models.Monitor, error) {
			return model.Query[models.Monitor]().
				WhereEq("user_id", user.ID).
				OrderBy("id").
				Get(ctx)
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	visibleIDs := make([]int64, len(filteredMonitors))
	for i, m := range filteredMonitors {
		visibleIDs[i] = m.ID
	}

	allIDs := make([]int64, len(allMonitors))
	var summary actions.StatusSummary
	summary.Total = len(allMonitors)
	for i, m := range allMonitors {
		allIDs[i] = m.ID
		switch m.Status {
		case models.MonitorUp:
			summary.Up++
		case models.MonitorDown:
			summary.Down++
		case models.MonitorPaused:
			summary.Paused++
		default:
			summary.Pending++
		}
	}

	checksMap, activeIncidents, err := task.Both(r,
		func(ctx context.Context) (map[int64][]models.CheckResult, error) {
			return actions.LoadRecentChecksByMonitor(ctx, visibleIDs, 24)
		},
		func(ctx context.Context) (int, error) {
			if len(allIDs) == 0 {
				return 0, nil
			}
			return model.Query[models.Incident]().
				WhereIn("monitor_id", allIDs).
				WhereNe("status", models.IncidentResolved).
				Count(ctx)
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	summary.ActiveIncidents = activeIncidents

	enriched := make([]actions.MonitorWithSummary, len(filteredMonitors))
	var uptimeTotal float64
	var latencySum int
	var latencyCount int

	for i, m := range filteredMonitors {
		checks := checksMap[m.ID]
		if checks == nil {
			checks = []models.CheckResult{}
		}
		metrics := actions.ComputeMetrics(checks)
		uptimeTotal += metrics.UptimePct
		if metrics.AvgLatencyMs > 0 {
			latencySum += metrics.AvgLatencyMs
			latencyCount++
		}
		enriched[i] = actions.MonitorWithSummary{
			Monitor:      m,
			Metrics:      metrics,
			RecentChecks: checks,
		}
	}

	avgUptime := 100.0
	if len(enriched) > 0 {
		avgUptime = math.Round((uptimeTotal/float64(len(enriched)))*100) / 100
	}
	avgLatency := 0
	if latencyCount > 0 {
		avgLatency = latencySum / latencyCount
	}

	head.Merge(r, head.Head{Title: "Dashboard"})

	return inertia.Render("Dashboard/Index", inertia.Props{
		"monitors": enriched,
		"summary":  summary,
		"kpis": map[string]any{
			"overall_uptime_pct": avgUptime,
			"avg_latency_ms":     avgLatency,
		},
		"filters": filters,
	})
}
