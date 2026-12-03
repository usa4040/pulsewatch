package models

import (
	"time"

	"go.laravel.com/auth"
)

type IncidentStatus string

const (
	IncidentInvestigating IncidentStatus = "investigating"
	IncidentAcknowledged  IncidentStatus = "acknowledged"
	IncidentResolved      IncidentStatus = "resolved"
)

type IncidentSeverity string

const (
	SeverityDegraded IncidentSeverity = "degraded"
	SeverityMajor    IncidentSeverity = "major"
)

type Incident struct {
	ID             int64            `json:"id"`
	MonitorID      int64            `json:"monitor_id"`
	Title          string           `json:"title"`
	Status         IncidentStatus   `json:"status" db:",default"`
	Severity       IncidentSeverity `json:"severity" db:",default"`
	StartedAt      time.Time        `json:"started_at"`
	AcknowledgedAt *time.Time       `json:"acknowledged_at"`
	ResolvedAt     *time.Time       `json:"resolved_at"`
	Summary        *string          `json:"summary"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`

	Monitor      *Monitor         `json:"monitor,omitzero" model:"belongs_to"`
	Updates      []IncidentUpdate `json:"updates,omitzero" model:"has_many"`
	UpdatesCount *int             `json:"updates_count,omitzero" model:"count"`
}

func ViewIncident(monitor *Monitor) auth.Ability[User] {
	return ownerOrNotFound(monitor)
}

func UpdateIncident(monitor *Monitor) auth.Ability[User] {
	return ownerOrNotFound(monitor)
}
