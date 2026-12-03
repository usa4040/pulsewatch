package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentsTable(ctx context.Context) error {
	return schema.Create(ctx, "incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.String("status").Default("investigating")
		table.String("severity").Default("degraded")
		table.Timestamp("started_at")
		table.Timestamp("acknowledged_at").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Text("summary").Nullable()
		table.Timestamps()

		table.Index("monitor_id", "status")
	})
}
