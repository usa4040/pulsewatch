package monitortoggles

import (
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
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

	if monitor.Status == models.MonitorPaused {
		if err := model.Update(r, &monitor, db.Values{
			"status":        models.MonitorPending,
			"next_check_at": nil,
		}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Monitor resumed.")
	} else {
		if err := model.Update(r, &monitor, db.Values{
			"status": models.MonitorPaused,
		}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", "Monitor paused.")
	}

	_ = cache.Forget(r, actions.PublicStatusCacheKey)
	return web.Back()
}
