package incidents

import (
	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Status string `json:"status"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	q := model.Query[models.Incident]().
		WhereHas("monitor", func(m *model.Builder[models.Monitor]) *model.Builder[models.Monitor] {
			return m.WhereEq("user_id", user.ID)
		}).
		With("monitor").
		WithCount("updates")

	switch filters.Status {
	case "open":
		q = q.WhereNe("status", models.IncidentResolved)
	case "resolved":
		q = q.WhereEq("status", models.IncidentResolved)
	}

	incidents, err := q.OrderByDesc("started_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Incidents"})

	return inertia.Render("Incidents/Index", inertia.Props{
		"incidents": incidents,
		"filters":   filters,
	})
}

func Show(r *web.Request) *web.Response {
	incident, err := model.Query[models.Incident]().
		With("monitor").
		WithQuery("updates", func(q *model.Builder[models.IncidentUpdate]) *model.Builder[models.IncidentUpdate] {
			return q.With("user").OrderBy("created_at").OrderBy("id")
		}).
		FromRoute(r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(incident.Monitor)); err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: incident.Title})

	return inertia.Render("Incidents/Show", inertia.Props{
		"incident": incident,
	})
}
