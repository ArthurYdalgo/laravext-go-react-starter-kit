package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheForgotPasswordPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertSee(`(guest)/forgot-password/page.tsx`)
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.PostJSON("/api/forgot-password", map[string]any{"email": user.Email}).
		AssertOK().
		AssertJSONPath("status", "A reset link will be sent if the account exists.")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want 1", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.Get(link.RequestURI()).AssertOK().AssertSee(`(guest)/reset-password/{token}/page.tsx`)

	client.PostJSON("/api/reset-password", map[string]any{
		"token":                 strings.TrimPrefix(link.Path, "/reset-password/"),
		"email":                 user.Email,
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertNoContent()

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "new-password"}).
		AssertNoContent().
		AssertAuthenticatedAs(&user)
}

func TestAnInvalidResetTokenIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/reset-password", map[string]any{
		"token":                 "invalid",
		"email":                 user.Email,
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertUnprocessable().AssertInvalid("email")
}
