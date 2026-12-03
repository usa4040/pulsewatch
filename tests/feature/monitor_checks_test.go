package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
	"app/workflows"
)

func TestMonitorProbeRecordsSuccessAndFailureKeyword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keyword := "ok"
	monitor := client.Create(factories.Monitor.For("user", user), func(m *models.Monitor) {
		m.URL = "https://service.example.com/health"
		m.Keyword = &keyword
		m.FailureThreshold = 2
	})

	httpFake := httpclienttest.New(client).
		Respond("service.example.com/health", httpclienttest.NewSequence(
			httpclienttest.Text(`{"status":"ok"}`),
			httpclienttest.Text(`{"status":"degraded"}`),
		))

	client.ActingAs(&user).
		Post(fmt.Sprintf("/monitors/%d/checks", monitor.ID), nil).
		AssertRedirect(fmt.Sprintf("/monitors/%d", monitor.ID))

	client.AssertDatabaseHas("monitors", db.Values{
		"id":                   monitor.ID,
		"status":               "up",
		"consecutive_failures": 0,
	})
	client.AssertDatabaseHas("check_results", db.Values{
		"monitor_id": monitor.ID,
		"succeeded":  true,
	})

	client.ActingAs(&user).
		Post(fmt.Sprintf("/monitors/%d/checks", monitor.ID), nil).
		AssertRedirect(fmt.Sprintf("/monitors/%d", monitor.ID))

	client.AssertDatabaseHas("monitors", db.Values{
		"id":                   monitor.ID,
		"status":               "up",
		"consecutive_failures": 1,
	})
	client.AssertDatabaseHas("check_results", db.Values{
		"monitor_id": monitor.ID,
		"succeeded":  false,
	})
	httpFake.AssertSentCount(2)
}

func TestConsecutiveFailuresOpenIncidentAndRecoveryResolvesIt(t *testing.T) {
	client := tests.New(t)
	dispatched := eventtest.New(client)
	started := workflowtest.New(client)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", user), func(m *models.Monitor) {
		m.URL = "https://worker.example.com/health"
		m.FailureThreshold = 2
	})

	httpclienttest.New(client).
		Respond("worker.example.com/health", httpclienttest.NewSequence(
			httpclienttest.Status(503),
			httpclienttest.Status(503),
			httpclienttest.Status(200),
		))

	checkURL := fmt.Sprintf("/monitors/%d/checks", monitor.ID)
	showURL := fmt.Sprintf("/monitors/%d", monitor.ID)

	client.ActingAs(&user).Post(checkURL, nil).AssertRedirect(showURL)
	client.AssertDatabaseCount("incidents", 0)

	client.ActingAs(&user).Post(checkURL, nil).AssertRedirect(showURL)
	client.AssertDatabaseHas("monitors", db.Values{
		"id":                   monitor.ID,
		"status":               "down",
		"consecutive_failures": 2,
	})
	client.AssertDatabaseHas("incidents", db.Values{
		"monitor_id": monitor.ID,
		"status":     "investigating",
	})
	dispatched.AssertDispatched[events.IncidentOpened]()
	started.AssertStarted[workflows.IncidentEscalation]()

	client.ActingAs(&user).Post(checkURL, nil).AssertRedirect(showURL)
	client.AssertDatabaseHas("monitors", db.Values{
		"id":                   monitor.ID,
		"status":               "up",
		"consecutive_failures": 0,
	})
	client.AssertDatabaseHas("incidents", db.Values{
		"monitor_id": monitor.ID,
		"status":     "resolved",
	})
	dispatched.AssertDispatched[events.IncidentResolved]()
}

func TestCheckAllConcurrentlyProbesActiveMonitorsAndSkipsPaused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	m1 := client.Create(factories.Monitor.For("user", user), func(m *models.Monitor) {
		m.URL = "https://one.example.com/up"
	})
	m2 := client.Create(factories.Monitor.For("user", user), func(m *models.Monitor) {
		m.URL = "https://two.example.com/up"
	})
	paused := client.Create(factories.Monitor.For("user", user).State(factories.MonitorPaused), func(m *models.Monitor) {
		m.URL = "https://paused.example.com/up"
	})

	httpFake := httpclienttest.New(client).
		Respond("*", httpclienttest.Status(200))

	client.ActingAs(&user).
		Post("/monitors/check-all", nil).
		AssertRedirect("/dashboard")

	httpFake.AssertSentCount(2)

	c1, err := model.Query[models.CheckResult]().WhereEq("monitor_id", m1.ID).Count(client.Context())
	if err != nil || c1 != 1 {
		t.Fatalf("expected 1 check for m1, got %d (err=%v)", c1, err)
	}
	c2, err := model.Query[models.CheckResult]().WhereEq("monitor_id", m2.ID).Count(client.Context())
	if err != nil || c2 != 1 {
		t.Fatalf("expected 1 check for m2, got %d (err=%v)", c2, err)
	}
	cPaused, err := model.Query[models.CheckResult]().WhereEq("monitor_id", paused.ID).Count(client.Context())
	if err != nil || cPaused != 0 {
		t.Fatalf("expected 0 checks for paused monitor, got %d (err=%v)", cPaused, err)
	}
}
