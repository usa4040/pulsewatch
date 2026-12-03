package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Monitor = factory.New(func(fake *factory.Faker) models.Monitor {
	return models.Monitor{
		Name:             fake.Words(2),
		Slug:             fake.Unique().Slug(),
		URL:              "https://example.com/health",
		Method:           "GET",
		ExpectedStatus:   200,
		IntervalSeconds:  60,
		TimeoutSeconds:   10,
		FailureThreshold: 2,
		Status:           models.MonitorUp,
		IsPublic:         true,
	}
}).For("user", User)

func MonitorUp(fake *factory.Faker, monitor *models.Monitor) {
	statusCode := 200
	latency := 42
	now := fake.Now()
	monitor.Status = models.MonitorUp
	monitor.ConsecutiveFailures = 0
	monitor.LastStatusCode = &statusCode
	monitor.LastLatencyMs = &latency
	monitor.LastCheckedAt = &now
}

func MonitorDown(fake *factory.Faker, monitor *models.Monitor) {
	statusCode := 503
	latency := 310
	errMsg := "expected HTTP 200, got 503"
	now := fake.Now()
	monitor.Status = models.MonitorDown
	monitor.ConsecutiveFailures = 2
	monitor.LastStatusCode = &statusCode
	monitor.LastLatencyMs = &latency
	monitor.LastError = &errMsg
	monitor.LastCheckedAt = &now
}

func MonitorPaused(_ *factory.Faker, monitor *models.Monitor) {
	monitor.Status = models.MonitorPaused
}

func MonitorPrivate(_ *factory.Faker, monitor *models.Monitor) {
	monitor.IsPublic = false
}
