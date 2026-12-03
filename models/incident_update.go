package models

import "time"

type UpdateKind string

const (
	UpdateOpened       UpdateKind = "opened"
	UpdateAcknowledged UpdateKind = "acknowledged"
	UpdateEscalated    UpdateKind = "escalated"
	UpdateNote         UpdateKind = "note"
	UpdateResolved     UpdateKind = "resolved"
)

type IncidentUpdate struct {
	ID         int64      `json:"id"`
	IncidentID int64      `json:"incident_id"`
	UserID     *int64     `json:"user_id"`
	Kind       UpdateKind `json:"kind"`
	Message    string     `json:"message"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Incident *Incident `json:"incident,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}
