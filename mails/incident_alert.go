package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type IncidentAlert struct {
	Incident  models.Incident
	Monitor   models.Monitor
	Escalated bool
}

func (m IncidentAlert) Build() mail.Message {
	subject := fmt.Sprintf("[PulseWatch] Alert: %s is down", m.Monitor.Name)
	if m.Escalated {
		subject = fmt.Sprintf("[PulseWatch] ESCALATED (Major): %s remains unacknowledged", m.Monitor.Name)
	}

	return mail.Message{
		Subject: subject,
		View:    "mails.incident-alert",
		Data:    m,
	}
}
