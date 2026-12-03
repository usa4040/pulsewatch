package actions

import (
	"context"
	"fmt"
	"math"
	"slices"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type MonitorMetrics struct {
	UptimePct    float64 `json:"uptime_pct"`
	AvgLatencyMs int     `json:"avg_latency_ms"`
	P50LatencyMs int     `json:"p50_latency_ms"`
	P95LatencyMs int     `json:"p95_latency_ms"`
	TotalChecks  int     `json:"total_checks"`
}

type MonitorWithSummary struct {
	models.Monitor
	Metrics      MonitorMetrics       `json:"metrics"`
	RecentChecks []models.CheckResult `json:"recent_checks"`
}

type StatusSummary struct {
	Total           int `json:"total"`
	Up              int `json:"up"`
	Down            int `json:"down"`
	Paused          int `json:"paused"`
	Pending         int `json:"pending"`
	ActiveIncidents int `json:"active_incidents"`
}

type PublicStatusSnapshot struct {
	Status    string               `json:"status"`
	UpdatedAt time.Time            `json:"updated_at"`
	Summary   StatusSummary        `json:"summary"`
	Monitors  []MonitorWithSummary `json:"monitors"`
	Incidents []models.Incident    `json:"incidents"`
}

func ComputeMetrics(checks []models.CheckResult) MonitorMetrics {
	if len(checks) == 0 {
		return MonitorMetrics{UptimePct: 100.0}
	}

	var succeededCount int
	var latencySum int
	latencies := make([]int, 0, len(checks))

	for _, c := range checks {
		if c.Succeeded {
			succeededCount++
		}
		latencySum += c.LatencyMs
		latencies = append(latencies, c.LatencyMs)
	}

	slices.Sort(latencies)
	uptime := math.Round((float64(succeededCount)/float64(len(checks)))*10000) / 100

	return MonitorMetrics{
		UptimePct:    uptime,
		AvgLatencyMs: latencySum / len(checks),
		P50LatencyMs: percentile(latencies, 0.50),
		P95LatencyMs: percentile(latencies, 0.95),
		TotalChecks:  len(checks),
	}
}

func LoadRecentChecksByMonitor(ctx context.Context, monitorIDs []int64, perMonitor int) (map[int64][]models.CheckResult, error) {
	grouped := make(map[int64][]models.CheckResult, len(monitorIDs))
	if len(monitorIDs) == 0 || perMonitor <= 0 {
		return grouped, nil
	}

	rows, err := model.Query[models.CheckResult]().
		WhereIn("monitor_id", monitorIDs).
		OrderByDesc("checked_at").
		OrderByDesc("id").
		Limit(len(monitorIDs) * perMonitor).
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load recent checks: %w", err)
	}

	for _, row := range rows {
		if len(grouped[row.MonitorID]) < perMonitor {
			grouped[row.MonitorID] = append(grouped[row.MonitorID], row)
		}
	}

	for id, checks := range grouped {
		slices.Reverse(checks)
		grouped[id] = checks
	}

	return grouped, nil
}

func LoadPublicStatus(ctx context.Context) (PublicStatusSnapshot, error) {
	return cache.Remember(ctx, PublicStatusCacheKey, 30*time.Second, func(ctx context.Context) (PublicStatusSnapshot, error) {
		monitors, err := model.Query[models.Monitor]().
			WhereEq("is_public", true).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return PublicStatusSnapshot{}, fmt.Errorf("load public monitors: %w", err)
		}

		ids := make([]int64, len(monitors))
		var summary StatusSummary
		summary.Total = len(monitors)

		for i, m := range monitors {
			ids[i] = m.ID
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

		checksMap, err := LoadRecentChecksByMonitor(ctx, ids, 30)
		if err != nil {
			return PublicStatusSnapshot{}, err
		}

		enriched := make([]MonitorWithSummary, len(monitors))
		for i, m := range monitors {
			checks := checksMap[m.ID]
			if checks == nil {
				checks = []models.CheckResult{}
			}
			enriched[i] = MonitorWithSummary{
				Monitor:      m,
				Metrics:      ComputeMetrics(checks),
				RecentChecks: checks,
			}
		}

		incidents := []models.Incident{}
		if len(ids) > 0 {
			incidents, err = model.Query[models.Incident]().
				WhereIn("monitor_id", ids).
				With("monitor").
				WithQuery("updates", func(q *model.Builder[models.IncidentUpdate]) *model.Builder[models.IncidentUpdate] {
					return q.OrderBy("created_at").OrderBy("id")
				}).
				OrderByDesc("started_at").
				OrderByDesc("id").
				Limit(10).
				Get(ctx)
			if err != nil {
				return PublicStatusSnapshot{}, fmt.Errorf("load public incidents: %w", err)
			}
		}

		hasMajor := false
		for _, inc := range incidents {
			if inc.Status != models.IncidentResolved {
				summary.ActiveIncidents++
				if inc.Severity == models.SeverityMajor {
					hasMajor = true
				}
			}
		}

		overallStatus := "operational"
		if hasMajor || (summary.Total > 0 && summary.Down*2 >= summary.Total && summary.Down > 0) {
			overallStatus = "outage"
		} else if summary.Down > 0 || summary.ActiveIncidents > 0 {
			overallStatus = "degraded"
		}

		return PublicStatusSnapshot{
			Status:    overallStatus,
			UpdatedAt: date.Now(ctx),
			Summary:   summary,
			Monitors:  enriched,
			Incidents: incidents,
		}, nil
	})
}

func percentile(sorted []int, p float64) int {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(math.Ceil(p*float64(len(sorted)))) - 1
	idx = max(0, min(idx, len(sorted)-1))
	return sorted[idx]
}
