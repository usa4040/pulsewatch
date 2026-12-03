package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
	"app/workflows"
)

func TestIncidentEscalationWorkflowEscalatesUnacknowledgedIncidentAfter15Minutes(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", user).State(factories.MonitorDown))
	incident := client.Create(factories.Incident.For("monitor", monitor))

	run := workflowtest.Start(client, workflows.IncidentEscalation{IncidentID: incident.ID})

	emails.AssertSent(func(m mails.IncidentAlert, email *mail.Email) bool {
		return !m.Escalated && email.HasTo(user.Email)
	})
	run.AssertSleeping()

	client.Travel(16 * time.Minute)
	run.Advance()

	run.AssertCompleted()
	client.AssertDatabaseHas("incidents", db.Values{
		"id":       incident.ID,
		"severity": "major",
	})
	client.AssertDatabaseHas("incident_updates", db.Values{
		"incident_id": incident.ID,
		"kind":        "escalated",
	})
	emails.AssertSent(func(m mails.IncidentAlert, email *mail.Email) bool {
		return m.Escalated && email.HasTo(user.Email)
	})
}

func TestIncidentEscalationWorkflowSkipsEscalationWhenAcknowledged(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	monitor := client.Create(factories.Monitor.For("user", user).State(factories.MonitorDown))
	incident := client.Create(factories.Incident.For("monitor", monitor))

	run := workflowtest.Start(client, workflows.IncidentEscalation{IncidentID: incident.ID})
	run.AssertSleeping()

	_, err := db.Table("incidents").
		WhereEq("id", incident.ID).
		Update(client.Context(), db.Values{"status": "acknowledged"})
	if err != nil {
		t.Fatalf("failed to acknowledge incident: %v", err)
	}

	client.Travel(16 * time.Minute)
	run.Advance()

	run.AssertCompleted()
	client.AssertDatabaseHas("incidents", db.Values{
		"id":       incident.ID,
		"severity": "degraded",
	})
	emails.AssertSentTimes[mails.IncidentAlert](1)
}
