package models

import "time"

type CheckResult struct {
	ID            int64     `json:"id"`
	MonitorID     int64     `json:"monitor_id"`
	StatusCode    *int      `json:"status_code"`
	LatencyMs     int       `json:"latency_ms"`
	Succeeded     bool      `json:"succeeded"`
	ResponseBytes int       `json:"response_bytes" db:",default"`
	ErrorMessage  *string   `json:"error_message"`
	CheckedAt     time.Time `json:"checked_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Monitor *Monitor `json:"monitor,omitzero" model:"belongs_to"`
}
