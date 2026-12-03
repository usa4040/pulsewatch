package workflows

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/mails"
	"app/models"
)

type IncidentEscalation struct {
	IncidentID int64 `json:"incident_id"`
}

func (IncidentEscalation) WorkflowName() string {
	return "incidents.escalation"
}

func (w IncidentEscalation) Handle(run *workflow.Run) error {
	if err := run.Do("send initial alert", w.sendInitialAlert); err != nil {
		return err
	}

	if err := run.Sleep(15 * time.Minute); err != nil {
		return err
	}

	stillInvestigating, err := run.Step("check incident status", w.isStillInvestigating)
	if err != nil || !stillInvestigating {
		return err
	}

	return run.Do("escalate incident", w.escalateIncident)
}

func (w IncidentEscalation) sendInitialAlert(ctx context.Context) error {
	return w.notifyOwner(ctx, false)
}

func (w IncidentEscalation) isStillInvestigating(ctx context.Context) (bool, error) {
	incident, err := model.Find[models.Incident](ctx, w.IncidentID)
	if err != nil {
		if db.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}

	return incident.Status == models.IncidentInvestigating, nil
}

func (w IncidentEscalation) escalateIncident(ctx context.Context) error {
	incident, err := model.Find[models.Incident](ctx, w.IncidentID)
	if err != nil {
		return err
	}

	if err := model.Update(ctx, &incident, db.Values{
		"severity": models.SeverityMajor,
	}); err != nil {
		return err
	}

	update := models.IncidentUpdate{
		IncidentID: incident.ID,
		Kind:       models.UpdateEscalated,
		Message:    "Incident remained unacknowledged after 15 minutes; severity escalated to major.",
	}
	if err := model.Create(ctx, &update); err != nil {
		return err
	}

	return w.notifyOwner(ctx, true)
}

func (w IncidentEscalation) notifyOwner(ctx context.Context, escalated bool) error {
	incident, err := model.Find[models.Incident](ctx, w.IncidentID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil
		}
		return err
	}

	monitor, err := model.Find[models.Monitor](ctx, incident.MonitorID)
	if err != nil {
		return err
	}

	owner, err := model.Find[models.User](ctx, monitor.UserID)
	if err != nil {
		return err
	}

	return mail.To(&owner).Send(ctx, mails.IncidentAlert{
		Incident:  incident,
		Monitor:   monitor,
		Escalated: escalated,
	})
}
