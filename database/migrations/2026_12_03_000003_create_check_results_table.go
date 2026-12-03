package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCheckResultsTable(ctx context.Context) error {
	return schema.Create(ctx, "check_results", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("monitor_id").Constrained().CascadeOnDelete()
		table.Integer("status_code").Nullable()
		table.Integer("latency_ms")
		table.Boolean("succeeded")
		table.Integer("response_bytes").Default(0)
		table.String("error_message").Nullable()
		table.Timestamp("checked_at")
		table.Timestamps()

		table.Index("monitor_id", "checked_at")
	})
}
