package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPublicStatusPageShowsOnlyPublicMonitors(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	pub := client.Create(factories.Monitor.For("user", user).State(factories.MonitorUp), func(m *models.Monitor) {
		m.Name = "Public API"
		m.Slug = "public-api"
		m.IsPublic = true
	})
	priv := client.Create(factories.Monitor.For("user", user).State(factories.MonitorPrivate), func(m *models.Monitor) {
		m.Name = "Secret Admin"
		m.Slug = "secret-admin"
		m.IsPublic = false
	})

	client.Get("/").
		AssertOK().
		AssertInertia("Status/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("status", "operational").
				Count("monitors", 1).
				First("monitors", func(m *webtest.JSON) {
					m.Equals("name", pub.Name).Etc()
				}).
				Etc()
		})

	client.Get("/status/"+pub.Slug).
		AssertOK().
		AssertInertia("Status/Show").
		AssertProp("monitor.name", pub.Name)

	client.Get("/status/" + priv.Slug).AssertNotFound()
}

func TestPublicStatusJSONAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	pub := client.Create(factories.Monitor.For("user", user).State(factories.MonitorUp), func(m *models.Monitor) {
		m.Name = "Edge CDN"
		m.Slug = "edge-cdn"
		m.IsPublic = true
	})
	priv := client.Create(factories.Monitor.For("user", user).State(factories.MonitorPrivate), func(m *models.Monitor) {
		m.Name = "Internal DB"
		m.Slug = "internal-db"
		m.IsPublic = false
	})

	client.GetJSON("/api/v1/status").
		AssertOK().
		AssertJSONMatches(func(json *webtest.JSON) {
			json.Equals("status", "operational").
				Count("monitors", 1).
				First("monitors", func(m *webtest.JSON) {
					m.Equals("slug", pub.Slug).Etc()
				}).
				Etc()
		})

	client.GetJSON("/api/v1/monitors/" + pub.Slug).
		AssertOK().
		AssertJSONMatches(func(json *webtest.JSON) {
			json.Scope("monitor", func(m *webtest.JSON) {
				m.Equals("slug", pub.Slug).Etc()
			}).Etc()
		})

	client.GetJSON("/api/v1/monitors/" + priv.Slug).AssertNotFound()
}
