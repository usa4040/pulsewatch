package actions

import (
	"context"
	"fmt"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func AcknowledgeIncident(ctx context.Context, incident *models.Incident, userID int64) error {
	if incident.Status != models.IncidentInvestigating {
		return nil
	}

	now := date.Now(ctx)
	if err := model.Update(ctx, incident, db.Values{
		"status":          models.IncidentAcknowledged,
		"acknowledged_at": now,
	}); err != nil {
		return fmt.Errorf("acknowledge incident: %w", err)
	}

	update := models.IncidentUpdate{
		IncidentID: incident.ID,
		UserID:     &userID,
		Kind:       models.UpdateAcknowledged,
		Message:    "Incident acknowledged by responder.",
	}
	if err := model.Create(ctx, &update); err != nil {
		return fmt.Errorf("create acknowledged update: %w", err)
	}

	_ = cache.Forget(ctx, PublicStatusCacheKey)
	return nil
}

func AddIncidentUpdate(ctx context.Context, incident *models.Incident, userID int64, message string) error {
	update := models.IncidentUpdate{
		IncidentID: incident.ID,
		UserID:     &userID,
		Kind:       models.UpdateNote,
		Message:    message,
	}
	if err := model.Create(ctx, &update); err != nil {
		return fmt.Errorf("create incident note: %w", err)
	}

	_ = cache.Forget(ctx, PublicStatusCacheKey)
	return nil
}

func ResolveIncident(ctx context.Context, incident *models.Incident, userID int64) error {
	if incident.Status == models.IncidentResolved {
		return nil
	}

	now := date.Now(ctx)
	values := db.Values{
		"status":      models.IncidentResolved,
		"resolved_at": now,
	}
	if incident.AcknowledgedAt == nil {
		values["acknowledged_at"] = now
	}

	if err := model.Update(ctx, incident, values); err != nil {
		return fmt.Errorf("resolve incident: %w", err)
	}

	update := models.IncidentUpdate{
		IncidentID: incident.ID,
		UserID:     &userID,
		Kind:       models.UpdateResolved,
		Message:    "Incident marked resolved by responder.",
	}
	if err := model.Create(ctx, &update); err != nil {
		return fmt.Errorf("create resolved update: %w", err)
	}

	if err := event.Dispatch(ctx, events.IncidentResolved{
		IncidentID: incident.ID,
		MonitorID:  incident.MonitorID,
	}); err != nil {
		return fmt.Errorf("dispatch IncidentResolved: %w", err)
	}

	_ = cache.Forget(ctx, PublicStatusCacheKey)
	return nil
}
