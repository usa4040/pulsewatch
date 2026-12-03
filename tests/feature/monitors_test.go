package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanCreateUpdateToggleAndDeleteMonitors(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/monitors", url.Values{
			"name":              {"Checkout API"},
			"url":               {"https://api.example.com/health"},
			"method":            {"get"},
			"expected_status":   {"200"},
			"keyword":           {"healthy"},
			"interval_seconds":  {"60"},
			"timeout_seconds":   {"10"},
			"failure_threshold": {"2"},
			"is_public":         {"true"},
		}).
		AssertOK().
		AssertInertia("Monitors/Show").
		AssertProp("monitor.name", "Checkout API")

	monitor, err := model.Query[models.Monitor]().
		WhereEq("user_id", user.ID).
		WhereEq("slug", "checkout-api").
		First(client.Context())
	if err != nil {
		t.Fatalf("expected monitor to be created: %v", err)
	}

	client.ActingAs(&user).
		Get(fmt.Sprintf("/monitors/%d", monitor.ID)).
		AssertOK().
		AssertInertia("Monitors/Show").
		AssertProp("monitor.name", "Checkout API")

	client.ActingAs(&user).
		Put(fmt.Sprintf("/monitors/%d", monitor.ID), url.Values{
			"name":              {"Checkout API v2"},
			"url":               {"https://api.example.com/v2/health"},
			"method":            {"HEAD"},
			"expected_status":   {"204"},
			"interval_seconds":  {"120"},
			"timeout_seconds":   {"5"},
			"failure_threshold": {"3"},
		}).
		AssertRedirect(fmt.Sprintf("/monitors/%d", monitor.ID))

	client.AssertDatabaseHas("monitors", db.Values{
		"id":        monitor.ID,
		"name":      "Checkout API v2",
		"method":    "HEAD",
		"is_public": false,
	})

	client.ActingAs(&user).
		From("/dashboard").
		Post(fmt.Sprintf("/monitors/%d/toggle", monitor.ID), nil).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("monitors", db.Values{
		"id":     monitor.ID,
		"status": "paused",
	})

	client.ActingAs(&user).
		From("/dashboard").
		Post(fmt.Sprintf("/monitors/%d/toggle", monitor.ID), nil).
		AssertRedirect("/dashboard")

	client.AssertDatabaseHas("monitors", db.Values{
		"id":     monitor.ID,
		"status": "pending",
	})

	client.ActingAs(&user).
		Delete(fmt.Sprintf("/monitors/%d", monitor.ID)).
		AssertRedirect("/dashboard")

	client.AssertModelMissing(&monitor)
}

func TestMonitorValidationRejectsBadInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Post("/monitors", url.Values{
			"name":              {""},
			"url":               {"not-a-url"},
			"method":            {"TRACE"},
			"expected_status":   {"99"},
			"interval_seconds":  {"5"},
			"timeout_seconds":   {"0"},
			"failure_threshold": {"0"},
		}).
		AssertInvalid("name", "url", "method", "expected_status", "interval_seconds", "timeout_seconds", "failure_threshold")
}

func TestUsersCanFilterDashboardMonitors(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Monitor.For("user", user).State(factories.MonitorUp), func(m *models.Monitor) {
		m.Name = "Auth Gateway"
	})
	client.Create(factories.Monitor.For("user", user).State(factories.MonitorDown), func(m *models.Monitor) {
		m.Name = "Webhook Processor"
	})

	client.ActingAs(&user).
		Get("/dashboard?search=Webhook&status=down").
		AssertOK().
		AssertInertia("Dashboard/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("monitors", 1).
				First("monitors", func(m *webtest.JSON) {
					m.Equals("name", "Webhook Processor").Etc()
				})
		})
}

func TestUsersCannotAccessAnotherUsersMonitor(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", owner))

	client.ActingAs(&other).Get(fmt.Sprintf("/monitors/%d", monitor.ID)).AssertNotFound()
	client.ActingAs(&other).Get(fmt.Sprintf("/monitors/%d/edit", monitor.ID)).AssertNotFound()
	client.ActingAs(&other).Put(fmt.Sprintf("/monitors/%d", monitor.ID), url.Values{"name": {"Hack"}}).AssertNotFound()
	client.ActingAs(&other).Delete(fmt.Sprintf("/monitors/%d", monitor.ID)).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/monitors/%d/checks", monitor.ID), nil).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/monitors/%d/toggle", monitor.ID), nil).AssertNotFound()
}
