package listeners

import (
	"context"
	"log/slog"

	"go.laravel.com/cache"

	"app/actions"
	"app/events"
)

func OnIncidentOpened(ctx context.Context, e events.IncidentOpened) error {
	slog.WarnContext(ctx, "incident opened", "incident_id", e.IncidentID, "monitor_id", e.MonitorID)
	return cache.Forget(ctx, actions.PublicStatusCacheKey)
}

func OnIncidentResolved(ctx context.Context, e events.IncidentResolved) error {
	slog.InfoContext(ctx, "incident resolved", "incident_id", e.IncidentID, "monitor_id", e.MonitorID)
	return cache.Forget(ctx, actions.PublicStatusCacheKey)
}
