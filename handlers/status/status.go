package status

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	snapshot, err := actions.LoadPublicStatus(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "System Status"})

	return inertia.Render("Status/Index", inertia.Props{
		"status":    snapshot.Status,
		"updatedAt": snapshot.UpdatedAt,
		"summary":   snapshot.Summary,
		"monitors":  snapshot.Monitors,
		"incidents": snapshot.Incidents,
	})
}

func Show(r *web.Request) *web.Response {
	slug := r.PathValue("slug")

	monitor, err := model.Query[models.Monitor]().
		WhereEq("slug", slug).
		WhereEq("is_public", true).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	checksMap, err := actions.LoadRecentChecksByMonitor(r, []int64{monitor.ID}, 40)
	if err != nil {
		return web.Fail(err)
	}
	checks := checksMap[monitor.ID]
	if checks == nil {
		checks = []models.CheckResult{}
	}

	incidents, err := model.Query[models.Incident]().
		WhereEq("monitor_id", monitor.ID).
		WithQuery("updates", func(q *model.Builder[models.IncidentUpdate]) *model.Builder[models.IncidentUpdate] {
			return q.OrderBy("created_at").OrderBy("id")
		}).
		OrderByDesc("started_at").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: monitor.Name + " Status"})

	return inertia.Render("Status/Show", inertia.Props{
		"monitor":   monitor,
		"metrics":   actions.ComputeMetrics(checks),
		"checks":    checks,
		"incidents": incidents,
	})
}
