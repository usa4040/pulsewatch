package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var IncidentUpdate = factory.New(func(fake *factory.Faker) models.IncidentUpdate {
	return models.IncidentUpdate{
		Kind:    models.UpdateNote,
		Message: fake.Sentence(),
	}
}).For("incident", Incident)
