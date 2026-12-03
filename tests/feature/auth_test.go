package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreRedirectedFromDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/incidents").AssertRedirect("/login")
}

func TestUsersCanRegisterAndSignOut(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Alice Ops"},
		"email":                 {"Alice@PulseWatch.dev"},
		"password":              {"secret1234"},
		"password_confirmation": {"secret1234"},
	}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email": "alice@pulsewatch.dev",
		"name":  "Alice Ops",
	})

	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard/Index")
	client.Post("/logout", nil).AssertRedirect("/")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {"not-an-email"},
		"password":              {"short"},
		"password_confirmation": {"mismatch"},
	}).AssertInvalid("name", "email", "password")
}

func TestUsersCanSignInAndUseDemoAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "engineer@pulsewatch.dev"
	})

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertInvalid("email")

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/dashboard")

	demoClient := tests.New(t)
	demoClient.Seed("demo").
		Post("/demo-login", nil).
		AssertRedirect("/dashboard")
}
