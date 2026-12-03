package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentUpdatesTable(ctx context.Context) error {
	return schema.Create(ctx, "incident_updates", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("incident_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("kind")
		table.Text("message")
		table.Timestamps()

		table.Index("incident_id", "created_at")
	})
}
