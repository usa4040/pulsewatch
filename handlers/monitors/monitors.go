package monitors

import (
	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type MonitorForm struct {
	Name             string  `json:"name"`
	URL              string  `json:"url"`
	Method           string  `json:"method" transform:"uppercase"`
	ExpectedStatus   int     `json:"expected_status"`
	Keyword          *string `json:"keyword"`
	IntervalSeconds  int     `json:"interval_seconds"`
	TimeoutSeconds   int     `json:"timeout_seconds"`
	FailureThreshold int     `json:"failure_threshold"`
	IsPublic         bool    `json:"is_public"`
}

func (f *MonitorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.URL, rule.Required, rule.URL, rule.Max(255)),
		rule.Field(&f.Method, rule.Required, rule.In("GET", "HEAD", "POST")),
		rule.Field(&f.ExpectedStatus, rule.Required, rule.Between(100, 599)),
		rule.Field(&f.Keyword, rule.Max(120)),
		rule.Field(&f.IntervalSeconds, rule.Required, rule.Between(30, 3600)),
		rule.Field(&f.TimeoutSeconds, rule.Required, rule.Between(1, 30)),
		rule.Field(&f.FailureThreshold, rule.Required, rule.Between(1, 10)),
	)
}

func Create(r *web.Request) *web.Response {
	head.Merge(r, head.Head{Title: "New Monitor"})
	return inertia.Render("Monitors/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MonitorForm]()
	if err != nil {
		return web.Fail(err)
	}

	slug, err := actions.GenerateSlug(r, form.Name, 0)
	if err != nil {
		return web.Fail(err)
	}

	monitor := models.Monitor{
		UserID:           models.CurrentUser(r).ID,
		Name:             form.Name,
		Slug:             slug,
		URL:              form.URL,
		Method:           form.Method,
		ExpectedStatus:   form.ExpectedStatus,
		Keyword:          form.Keyword,
		IntervalSeconds:  form.IntervalSeconds,
		TimeoutSeconds:   form.TimeoutSeconds,
		FailureThreshold: form.FailureThreshold,
		Status:           models.MonitorPending,
		IsPublic:         form.IsPublic,
	}
	if err := model.Create(r, &monitor); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, actions.PublicStatusCacheKey)
	inertia.Flash(r, "toast", "Monitor created.")

	return web.RedirectRoute("monitors.show", "monitor", monitor.ID)
}

func Show(r *web.Request) *web.Response {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewMonitor(&monitor)); err != nil {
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
		Limit(15).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: monitor.Name})

	return inertia.Render("Monitors/Show", inertia.Props{
		"monitor":   monitor,
		"metrics":   actions.ComputeMetrics(checks),
		"checks":    checks,
		"incidents": incidents,
	})
}

func Edit(r *web.Request) *web.Response {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateMonitor(&monitor)); err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Edit " + monitor.Name})

	return inertia.Render("Monitors/Edit", inertia.Props{
		"monitor": monitor,
	})
}

func Update(r *web.Request) *web.Response {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateMonitor(&monitor)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[MonitorForm]()
	if err != nil {
		return web.Fail(err)
	}

	slug := monitor.Slug
	if form.Name != monitor.Name {
		slug, err = actions.GenerateSlug(r, form.Name, monitor.ID)
		if err != nil {
			return web.Fail(err)
		}
	}

	if err := model.Update(r, &monitor, db.Values{
		"name":              form.Name,
		"slug":              slug,
		"url":               form.URL,
		"method":            form.Method,
		"expected_status":   form.ExpectedStatus,
		"keyword":           form.Keyword,
		"interval_seconds":  form.IntervalSeconds,
		"timeout_seconds":   form.TimeoutSeconds,
		"failure_threshold": form.FailureThreshold,
		"is_public":         form.IsPublic,
	}); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, actions.PublicStatusCacheKey)
	inertia.Flash(r, "toast", "Monitor updated.")

	return web.RedirectRoute("monitors.show", "monitor", monitor.ID)
}

func Destroy(r *web.Request) *web.Response {
	monitor, err := model.FromRoute[models.Monitor](r, "monitor")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteMonitor(&monitor)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &monitor); err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, actions.PublicStatusCacheKey)
	inertia.Flash(r, "toast", "Monitor deleted.")

	return web.RedirectRoute("dashboard")
}
