package monitorchecks

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateMonitor(&monitor)); err != nil {
		return web.Fail(err)
	}

	result, err := actions.RunCheck(r, &monitor)
	if err != nil {
		return web.Fail(err)
	}

	if result.Succeeded {
		statusCode := 0
		if result.StatusCode != nil {
			statusCode = *result.StatusCode
		}
		inertia.Flash(r, "toast", fmt.Sprintf("Probe succeeded: HTTP %d in %dms.", statusCode, result.LatencyMs))
	} else {
		reason := "probe failed"
		if result.ErrorMessage != nil {
			reason = *result.ErrorMessage
		}
		inertia.Flash(r, "toast", fmt.Sprintf("Probe failed (%s).", reason))
	}

	return web.RedirectRoute("monitors.show", "monitor", monitor.ID)
}

func StoreAll(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	monitors, err := model.Query[models.Monitor]().
		WhereEq("user_id", user.ID).
		WhereNe("status", models.MonitorPaused).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	checked, failed, err := actions.CheckMonitorsConcurrently(r, monitors, 5)
	if err != nil {
		return web.Fail(err)
	}

	if checked == 0 {
		inertia.Flash(r, "toast", "No active monitors to check.")
	} else if failed > 0 {
		inertia.Flash(r, "toast", fmt.Sprintf("Checked %d monitor(s) concurrently (%d failed).", checked, failed))
	} else {
		inertia.Flash(r, "toast", fmt.Sprintf("Checked %d monitor(s) concurrently: all healthy.", checked))
	}

	return web.RedirectRoute("dashboard")
}
