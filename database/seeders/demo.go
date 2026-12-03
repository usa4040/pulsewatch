package seeders

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type demoMonitorSeed struct {
	Name                string
	Slug                string
	URL                 string
	Keyword             *string
	IntervalSeconds     int
	Status              models.MonitorStatus
	ConsecutiveFailures int
	IsPublic            bool
	BaseLatency         int
	LastStatusCode      int
	LastError           *string
}

func demo(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("email", "demo@pulsewatch.dev").Exists(ctx)
	if err != nil || exists {
		return err
	}

	hashed, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	user := models.User{
		Name:            "デモエンジニア",
		Email:           "demo@pulsewatch.dev",
		EmailVerifiedAt: &now,
		Password:        hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	apiKeyword := "monitors"
	webhookErr := "expected HTTP 200, got 503 Service Unavailable"

	seeds := []demoMonitorSeed{
		{
			Name:            "PulseWatch Health API",
			Slug:            "pulsewatch-health-api",
			URL:             "http://127.0.0.1:8000/up",
			IntervalSeconds: 60,
			Status:          models.MonitorUp,
			IsPublic:        true,
			BaseLatency:     14,
			LastStatusCode:  200,
		},
		{
			Name:            "Public Status JSON Feed",
			Slug:            "public-status-json-feed",
			URL:             "http://127.0.0.1:8000/api/v1/status",
			Keyword:         &apiKeyword,
			IntervalSeconds: 60,
			Status:          models.MonitorUp,
			IsPublic:        true,
			BaseLatency:     26,
			LastStatusCode:  200,
		},
		{
			Name:            "GitHub API Gateway",
			Slug:            "github-api-gateway",
			URL:             "https://api.github.com/zen",
			IntervalSeconds: 120,
			Status:          models.MonitorUp,
			IsPublic:        true,
			BaseLatency:     88,
			LastStatusCode:  200,
		},
		{
			Name:                "Checkout Webhook Worker",
			Slug:                "checkout-webhook-worker",
			URL:                 "https://hooks.pulsewatch.example/checkout",
			IntervalSeconds:     60,
			Status:              models.MonitorDown,
			ConsecutiveFailures: 3,
			IsPublic:            true,
			BaseLatency:         412,
			LastStatusCode:      503,
			LastError:           &webhookErr,
		},
		{
			Name:            "Internal Billing Sync",
			Slug:            "internal-billing-sync",
			URL:             "https://billing.internal.pulsewatch.example/health",
			IntervalSeconds: 300,
			Status:          models.MonitorUp,
			IsPublic:        false,
			BaseLatency:     54,
			LastStatusCode:  200,
		},
	}

	var checkoutMonitor, billingMonitor models.Monitor

	for _, item := range seeds {
		lastChecked := now.Add(-1 * time.Minute)
		nextCheck := now.Add(time.Duration(item.IntervalSeconds) * time.Second)
		statusCode := item.LastStatusCode
		latency := item.BaseLatency

		m := models.Monitor{
			UserID:              user.ID,
			Name:                item.Name,
			Slug:                item.Slug,
			URL:                 item.URL,
			Method:              "GET",
			ExpectedStatus:      200,
			Keyword:             item.Keyword,
			IntervalSeconds:     item.IntervalSeconds,
			TimeoutSeconds:      10,
			FailureThreshold:    2,
			Status:              item.Status,
			ConsecutiveFailures: item.ConsecutiveFailures,
			IsPublic:            item.IsPublic,
			LastStatusCode:      &statusCode,
			LastLatencyMs:       &latency,
			LastError:           item.LastError,
			LastCheckedAt:       &lastChecked,
			NextCheckAt:         &nextCheck,
		}
		if err := model.Create(ctx, &m); err != nil {
			return err
		}

		if err := seedMonitorChecks(ctx, m, item, now); err != nil {
			return err
		}

		if m.Slug == "checkout-webhook-worker" {
			checkoutMonitor = m
		}
		if m.Slug == "internal-billing-sync" {
			billingMonitor = m
		}
	}

	return seedDemoIncidents(ctx, user, checkoutMonitor, billingMonitor, now)
}

func seedMonitorChecks(ctx context.Context, m models.Monitor, item demoMonitorSeed, now time.Time) error {
	const count = 30
	for i := count; i >= 1; i-- {
		checkedAt := now.Add(-time.Duration(i*5) * time.Minute)
		jitter := ((i * 17) % 19) - 9
		latency := max(4, item.BaseLatency+jitter)
		succeeded := true
		code := 200
		var errMsg *string

		if item.Status == models.MonitorDown && i <= 3 {
			succeeded = false
			code = 503
			latency = item.BaseLatency + i*35
			msg := "expected HTTP 200, got 503 Service Unavailable"
			errMsg = &msg
		} else if m.Slug == "internal-billing-sync" && (i == 18 || i == 17) {
			succeeded = false
			code = 502
			latency = 820
			msg := "upstream bad gateway (502)"
			errMsg = &msg
		}

		check := models.CheckResult{
			MonitorID:     m.ID,
			StatusCode:    &code,
			LatencyMs:     latency,
			Succeeded:     succeeded,
			ResponseBytes: 512 + (i * 37 % 640),
			ErrorMessage:  errMsg,
			CheckedAt:     checkedAt,
		}
		if err := model.Create(ctx, &check); err != nil {
			return err
		}
	}

	return nil
}

func seedDemoIncidents(ctx context.Context, user models.User, checkout, billing models.Monitor, now time.Time) error {
	openSummary := "連続したヘルスチェック失敗により、プライマリエッジノード上の Webhook ワーカーが 503 を返しています。"
	openIncident := models.Incident{
		MonitorID: checkout.ID,
		Title:     "Checkout Webhook Worker が応答不能です (HTTP 503)",
		Status:    models.IncidentInvestigating,
		Severity:  models.SeverityMajor,
		StartedAt: now.Add(-25 * time.Minute),
		Summary:   &openSummary,
	}
	if err := model.Create(ctx, &openIncident); err != nil {
		return err
	}

	openUpdates := []models.IncidentUpdate{
		{
			IncidentID: openIncident.ID,
			Kind:       models.UpdateOpened,
			Message:    "連続失敗しきい値（2回連続の 503 応答）を超過しました。Durable ワークフロー IncidentEscalation を起動しました。",
		},
		{
			IncidentID: openIncident.ID,
			Kind:       models.UpdateEscalated,
			Message:    "15分の待機ウィンドウ後も未対応だったため、重要度を「重大（major）」に引き上げ、アラートメールを再送しました。",
		},
	}
	for i := range openUpdates {
		if err := model.Create(ctx, &openUpdates[i]); err != nil {
			return err
		}
	}

	ackAt := now.Add(-6 * time.Hour)
	resolvedAt := now.Add(-5*time.Hour - 40*time.Minute)
	resolvedSummary := "上流決済ゲートウェイのコネクションプール枯渇解消後、自動的に復旧しました。"
	resolvedIncident := models.Incident{
		MonitorID:      billing.ID,
		Title:          "Internal Billing Sync で上流 502 エラーが発生しました",
		Status:         models.IncidentResolved,
		Severity:       models.SeverityDegraded,
		StartedAt:      now.Add(-6*time.Hour - 12*time.Minute),
		AcknowledgedAt: &ackAt,
		ResolvedAt:     &resolvedAt,
		Summary:        &resolvedSummary,
	}
	if err := model.Create(ctx, &resolvedIncident); err != nil {
		return err
	}

	resolvedUpdates := []models.IncidentUpdate{
		{
			IncidentID: resolvedIncident.ID,
			Kind:       models.UpdateOpened,
			Message:    "請求同期サービスからの連続した 502 Bad Gateway 応答を検知しました。",
		},
		{
			IncidentID: resolvedIncident.ID,
			UserID:     &user.ID,
			Kind:       models.UpdateAcknowledged,
			Message:    "担当者がインシデントを確認し、滞留していた上流コネクションのドレインを開始しました。",
		},
		{
			IncidentID: resolvedIncident.ID,
			Kind:       models.UpdateResolved,
			Message:    "エンドポイントが HTTP 200 OK を返したため、インシデントを自動解決しました。",
		},
	}
	for i := range resolvedUpdates {
		if err := model.Create(ctx, &resolvedUpdates[i]); err != nil {
			return err
		}
	}

	return nil
}
