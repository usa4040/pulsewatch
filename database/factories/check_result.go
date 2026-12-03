package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var CheckResult = factory.New(func(fake *factory.Faker) models.CheckResult {
	statusCode := 200
	return models.CheckResult{
		StatusCode:    &statusCode,
		LatencyMs:     fake.Number(18, 120),
		Succeeded:     true,
		ResponseBytes: fake.Number(128, 2048),
		CheckedAt:     fake.Now(),
	}
}).For("monitor", Monitor)

func CheckFailed(_ *factory.Faker, result *models.CheckResult) {
	statusCode := 503
	errMsg := "expected HTTP 200, got 503"
	result.StatusCode = &statusCode
	result.Succeeded = false
	result.ErrorMessage = &errMsg
}
