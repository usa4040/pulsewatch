package actions

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/task"
	"go.laravel.com/workflow"

	"app/events"
	"app/models"
	"app/workflows"
)

const PublicStatusCacheKey = "pulsewatch.public_status"

func GenerateSlug(ctx context.Context, name string, ignoreID int64) (string, error) {
	base := str.Slug(str.ASCII(name))
	if base == "" {
		base = "monitor"
	}

	candidate := base
	for suffix := 2; ; suffix++ {
		q := model.Query[models.Monitor]().WhereEq("slug", candidate)
		if ignoreID > 0 {
			q = q.WhereNe("id", ignoreID)
		}

		exists, err := q.Exists(ctx)
		if err != nil {
			return "", fmt.Errorf("check slug uniqueness: %w", err)
		}
		if !exists {
			return candidate, nil
		}

		candidate = fmt.Sprintf("%s-%d", base, suffix)
	}
}

func RunCheck(ctx context.Context, monitor *models.Monitor) (models.CheckResult, error) {
	now := date.Now(ctx)
	started := time.Now()

	res, reqErr := httpclient.Timeout(time.Duration(monitor.TimeoutSeconds)*time.Second).
		Send(ctx, monitor.Method, monitor.URL)

	latencyMs := max(1, int(time.Since(started).Milliseconds()))

	var statusCode *int
	var responseBytes int
	var errMsg *string
	succeeded := true

	if reqErr != nil {
		succeeded = false
		msg := str.Limit(reqErr.Error(), 240)
		errMsg = &msg
	} else {
		code := res.Status
		statusCode = &code
		responseBytes = len(res.Body)

		if res.Status != monitor.ExpectedStatus {
			succeeded = false
			msg := fmt.Sprintf("expected HTTP %d, got %d", monitor.ExpectedStatus, res.Status)
			errMsg = &msg
		} else if monitor.Keyword != nil && *monitor.Keyword != "" && !strings.Contains(res.Text(), *monitor.Keyword) {
			succeeded = false
			msg := fmt.Sprintf("response body missing keyword %q", *monitor.Keyword)
			errMsg = &msg
		}
	}

	result := models.CheckResult{
		MonitorID:     monitor.ID,
		StatusCode:    statusCode,
		LatencyMs:     latencyMs,
		Succeeded:     succeeded,
		ResponseBytes: responseBytes,
		ErrorMessage:  errMsg,
		CheckedAt:     now,
	}
	if err := model.Create(ctx, &result); err != nil {
		return result, fmt.Errorf("create check result: %w", err)
	}

	nextCheck := now.Add(time.Duration(monitor.IntervalSeconds) * time.Second)
	monitor.LastStatusCode = statusCode
	monitor.LastLatencyMs = &latencyMs
	monitor.LastError = errMsg
	monitor.LastCheckedAt = &now
	monitor.NextCheckAt = &nextCheck

	if succeeded {
		monitor.ConsecutiveFailures = 0
		monitor.Status = models.MonitorUp
	} else {
		monitor.ConsecutiveFailures++
		if monitor.ConsecutiveFailures >= monitor.FailureThreshold {
			monitor.Status = models.MonitorDown
		}
	}

	if err := model.Save(ctx, monitor); err != nil {
		return result, fmt.Errorf("update monitor: %w", err)
	}

	if !succeeded && monitor.ConsecutiveFailures >= monitor.FailureThreshold {
		if err := ensureOpenIncident(ctx, monitor, now, errMsg); err != nil {
			return result, err
		}
	} else if succeeded {
		if err := resolveOpenIncidents(ctx, monitor, now); err != nil {
			return result, err
		}
	}

	_ = cache.Forget(ctx, PublicStatusCacheKey)

	return result, nil
}

func CheckMonitorsConcurrently(ctx context.Context, monitors []models.Monitor, maxConcurrency int) (int, int, error) {
	if len(monitors) == 0 {
		return 0, 0, nil
	}
	if maxConcurrency <= 0 {
		maxConcurrency = 5
	}

	var checked atomic.Int64
	var failed atomic.Int64

	err := task.Each(ctx, monitors, maxConcurrency, func(taskCtx context.Context, m models.Monitor) error {
		res, err := RunCheck(taskCtx, &m)
		if err != nil {
			return err
		}
		checked.Add(1)
		if !res.Succeeded {
			failed.Add(1)
		}
		return nil
	})

	return int(checked.Load()), int(failed.Load()), err
}

func CheckDueMonitors(ctx context.Context) (int, error) {
	now := date.Now(ctx)

	monitors, err := model.Query[models.Monitor]().
		WhereNe("status", models.MonitorPaused).
		WhereGroup(func(q *model.Builder[models.Monitor]) *model.Builder[models.Monitor] {
			return q.WhereNull("next_check_at").OrWhereLe("next_check_at", now)
		}).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return 0, fmt.Errorf("query due monitors: %w", err)
	}

	checked, _, err := CheckMonitorsConcurrently(ctx, monitors, 5)
	return checked, err
}

func ensureOpenIncident(ctx context.Context, monitor *models.Monitor, now time.Time, errMsg *string) error {
	openExists, err := model.Query[models.Incident]().
		WhereEq("monitor_id", monitor.ID).
		WhereNe("status", models.IncidentResolved).
		Exists(ctx)
	if err != nil {
		return fmt.Errorf("check open incident: %w", err)
	}
	if openExists {
		return nil
	}

	incident := models.Incident{
		MonitorID: monitor.ID,
		Title:     fmt.Sprintf("%s is failing health checks", monitor.Name),
		Status:    models.IncidentInvestigating,
		Severity:  models.SeverityDegraded,
		StartedAt: now,
		Summary:   errMsg,
	}
	if err := model.Create(ctx, &incident); err != nil {
		return fmt.Errorf("create incident: %w", err)
	}

	reason := "Health check failed."
	if errMsg != nil && *errMsg != "" {
		reason = *errMsg
	}

	update := models.IncidentUpdate{
		IncidentID: incident.ID,
		Kind:       models.UpdateOpened,
		Message:    fmt.Sprintf("Monitor crossed failure threshold (%d consecutive failures): %s", monitor.ConsecutiveFailures, reason),
	}
	if err := model.Create(ctx, &update); err != nil {
		return fmt.Errorf("create incident update: %w", err)
	}

	if err := event.Dispatch(ctx, events.IncidentOpened{
		IncidentID: incident.ID,
		MonitorID:  monitor.ID,
	}); err != nil {
		return fmt.Errorf("dispatch IncidentOpened: %w", err)
	}

	key := fmt.Sprintf("incident.%d", incident.ID)
	if _, err := workflow.StartOnce(ctx, key, workflows.IncidentEscalation{IncidentID: incident.ID}); err != nil {
		return fmt.Errorf("start escalation workflow: %w", err)
	}

	return nil
}

func resolveOpenIncidents(ctx context.Context, monitor *models.Monitor, now time.Time) error {
	openIncidents, err := model.Query[models.Incident]().
		WhereEq("monitor_id", monitor.ID).
		WhereNe("status", models.IncidentResolved).
		Get(ctx)
	if err != nil {
		return fmt.Errorf("load open incidents: %w", err)
	}

	for i := range openIncidents {
		inc := &openIncidents[i]
		if err := model.Update(ctx, inc, db.Values{
			"status":      models.IncidentResolved,
			"resolved_at": now,
		}); err != nil {
			return fmt.Errorf("resolve incident %d: %w", inc.ID, err)
		}

		update := models.IncidentUpdate{
			IncidentID: inc.ID,
			Kind:       models.UpdateResolved,
			Message:    "Endpoint returned expected healthy response; incident resolved automatically.",
		}
		if err := model.Create(ctx, &update); err != nil {
			return fmt.Errorf("create resolved update: %w", err)
		}

		if err := event.Dispatch(ctx, events.IncidentResolved{
			IncidentID: inc.ID,
			MonitorID:  monitor.ID,
		}); err != nil {
			return fmt.Errorf("dispatch IncidentResolved: %w", err)
		}
	}

	return nil
}
