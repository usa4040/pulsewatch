package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/events"
	"app/tests"
)

func TestRespondersCanAcknowledgeUpdateAndResolveIncidents(t *testing.T) {
	client := tests.New(t)
	dispatched := eventtest.New(client)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", user).State(factories.MonitorDown))
	incident := client.Create(factories.Incident.For("monitor", monitor))

	client.ActingAs(&user).
		Get("/incidents?status=open").
		AssertOK().
		AssertInertia("Incidents/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("incidents", 1).Etc()
		})

	client.ActingAs(&user).
		Get(fmt.Sprintf("/incidents/%d", incident.ID)).
		AssertOK().
		AssertInertia("Incidents/Show")

	incidentURL := fmt.Sprintf("/incidents/%d", incident.ID)

	client.ActingAs(&user).
		From(incidentURL).
		Post(fmt.Sprintf("/incidents/%d/acknowledge", incident.ID), nil).
		AssertRedirect(incidentURL)

	client.AssertDatabaseHas("incidents", db.Values{
		"id":     incident.ID,
		"status": "acknowledged",
	})

	client.ActingAs(&user).
		From(incidentURL).
		Post(fmt.Sprintf("/incidents/%d/updates", incident.ID), url.Values{
			"message": {"Restarted upstream edge worker pool."},
		}).
		AssertRedirect(incidentURL)

	client.AssertDatabaseHas("incident_updates", db.Values{
		"incident_id": incident.ID,
		"kind":        "note",
		"message":     "Restarted upstream edge worker pool.",
	})

	client.ActingAs(&user).
		From(incidentURL).
		Post(fmt.Sprintf("/incidents/%d/resolve", incident.ID), nil).
		AssertRedirect(incidentURL)

	client.AssertDatabaseHas("incidents", db.Values{
		"id":     incident.ID,
		"status": "resolved",
	})
	dispatched.AssertDispatched[events.IncidentResolved]()
}

func TestUsersCannotManageAnotherUsersIncidents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", owner))
	incident := client.Create(factories.Incident.For("monitor", monitor))

	client.ActingAs(&other).Get(fmt.Sprintf("/incidents/%d", incident.ID)).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/incidents/%d/acknowledge", incident.ID), nil).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/incidents/%d/updates", incident.ID), url.Values{"message": {"Hi"}}).AssertNotFound()
	client.ActingAs(&other).Post(fmt.Sprintf("/incidents/%d/resolve", incident.ID), nil).AssertNotFound()
}
