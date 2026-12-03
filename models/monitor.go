package models

import (
	"time"

	"go.laravel.com/auth"
)

type MonitorStatus string

const (
	MonitorPending MonitorStatus = "pending"
	MonitorUp      MonitorStatus = "up"
	MonitorDown    MonitorStatus = "down"
	MonitorPaused  MonitorStatus = "paused"
)

type Monitor struct {
	ID                  int64         `json:"id"`
	UserID              int64         `json:"user_id"`
	Name                string        `json:"name"`
	Slug                string        `json:"slug"`
	URL                 string        `json:"url"`
	Method              string        `json:"method" db:",default"`
	ExpectedStatus      int           `json:"expected_status" db:",default"`
	Keyword             *string       `json:"keyword"`
	IntervalSeconds     int           `json:"interval_seconds" db:",default"`
	TimeoutSeconds      int           `json:"timeout_seconds" db:",default"`
	FailureThreshold    int           `json:"failure_threshold" db:",default"`
	Status              MonitorStatus `json:"status" db:",default"`
	ConsecutiveFailures int           `json:"consecutive_failures" db:",default"`
	IsPublic            bool          `json:"is_public"`
	LastStatusCode      *int          `json:"last_status_code"`
	LastLatencyMs       *int          `json:"last_latency_ms"`
	LastError           *string       `json:"last_error"`
	LastCheckedAt       *time.Time    `json:"last_checked_at"`
	NextCheckAt         *time.Time    `json:"next_check_at"`
	CreatedAt           time.Time     `json:"created_at"`
	UpdatedAt           time.Time     `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	CheckResults []CheckResult `json:"check_results,omitzero" model:"has_many"`
	Incidents    []Incident    `json:"incidents,omitzero" model:"has_many"`
}

func ViewMonitor(monitor *Monitor) auth.Ability[User] {
	return ownerOrNotFound(monitor)
}

func UpdateMonitor(monitor *Monitor) auth.Ability[User] {
	return ownerOrNotFound(monitor)
}

func DeleteMonitor(monitor *Monitor) auth.Ability[User] {
	return ownerOrNotFound(monitor)
}

func ownerOrNotFound(monitor *Monitor) auth.Ability[User] {
	return func(user *User) error {
		if user.ID != monitor.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
