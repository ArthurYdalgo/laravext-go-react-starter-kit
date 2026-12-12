package feature_test

import (
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/tests"
)

func TestTheRegistrationPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertSee(`(guest)/register/page.tsx`)
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.PostJSON("/api/register", map[string]any{
		"name":                  "Test User",
		"email":                 "test@example.com",
		"password":              "password",
		"password_confirmation": "password",
	}).AssertNoContent().AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})
	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
}

func TestRegistrationIsValidated(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/register", map[string]any{
		"name":                  "",
		"email":                 "Not-An-Email",
		"password":              "short",
		"password_confirmation": "other",
	}).AssertUnprocessable().AssertInvalid("name", "email", "password").AssertGuest()
}
