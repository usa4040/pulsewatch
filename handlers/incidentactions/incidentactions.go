package incidentactions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdateForm struct {
	Message string `json:"message"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required, rule.Max(1000)),
	)
}

func Acknowledge(r *web.Request) *web.Response {
	incident, err := model.Query[models.Incident]().
		With("monitor").
		FromRoute(r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(incident.Monitor)); err != nil {
		return web.Fail(err)
	}

	if err := actions.AcknowledgeIncident(r, &incident, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Incident acknowledged.")
	return web.Back()
}

func StoreUpdate(r *web.Request) *web.Response {
	incident, err := model.Query[models.Incident]().
		With("monitor").
		FromRoute(r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(incident.Monitor)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.AddIncidentUpdate(r, &incident, models.CurrentUser(r).ID, form.Message); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Timeline update posted.")
	return web.Back()
}

func Resolve(r *web.Request) *web.Response {
	incident, err := model.Query[models.Incident]().
		With("monitor").
		FromRoute(r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(incident.Monitor)); err != nil {
		return web.Fail(err)
	}

	if err := actions.ResolveIncident(r, &incident, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Incident marked resolved.")
	return web.Back()
}
