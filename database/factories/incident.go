package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Incident = factory.New(func(fake *factory.Faker) models.Incident {
	return models.Incident{
		Title:     "Endpoint health check failing",
		Status:    models.IncidentInvestigating,
		Severity:  models.SeverityDegraded,
		StartedAt: fake.Now(),
	}
}).For("monitor", Monitor)

func IncidentAcknowledged(fake *factory.Faker, incident *models.Incident) {
	now := fake.Now()
	incident.Status = models.IncidentAcknowledged
	incident.AcknowledgedAt = &now
}

func IncidentResolved(fake *factory.Faker, incident *models.Incident) {
	now := fake.Now()
	incident.Status = models.IncidentResolved
	incident.AcknowledgedAt = &now
	incident.ResolvedAt = &now
}
