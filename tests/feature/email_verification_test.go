package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheVerificationNoticeRendersForUnverifiedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/verify-email").AssertOK().AssertSee(`(app)/verify-email/page.tsx`)
}

func TestVerifiedUsersSkipTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/verify-email").AssertRedirect("/dashboard")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).PostJSON("/api/email/verification-notification", nil).
		AssertOK().
		AssertJSONPath("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want 1", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard?verified=1")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestEmailsAreNotVerifiedWithAnInvalidHash(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	link := client.TemporarySignedRoute("verification.verify", time.Hour, "id", user.ID, "hash", "wrong-hash")

	client.ActingAs(&user).Get(link).AssertForbidden()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestVerifiedUsersAreToldTheirEmailIsVerified(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/email/verification-notification", nil).
		AssertJSONPath("status", "email-already-verified")
}
