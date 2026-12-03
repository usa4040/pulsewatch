package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMonitorsTable(ctx context.Context) error {
	return schema.Create(ctx, "monitors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("slug").Unique()
		table.String("url")
		table.String("method").Default("GET")
		table.Integer("expected_status").Default(200)
		table.String("keyword").Nullable()
		table.Integer("interval_seconds").Default(60)
		table.Integer("timeout_seconds").Default(10)
		table.Integer("failure_threshold").Default(2)
		table.String("status").Default("pending")
		table.Integer("consecutive_failures").Default(0)
		table.Boolean("is_public").Default(true)
		table.Integer("last_status_code").Nullable()
		table.Integer("last_latency_ms").Nullable()
		table.String("last_error").Nullable()
		table.Timestamp("last_checked_at").Nullable()
		table.Timestamp("next_check_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "created_at")
		table.Index("status", "next_check_at")
	})
}
