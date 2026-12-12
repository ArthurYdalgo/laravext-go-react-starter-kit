package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertSee(`"mustVerifyEmail":true`)
	client.ActingAs(&user).Get("/settings").AssertRedirect("/settings/profile")
}

func TestTheProfileCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/api/settings/profile", map[string]any{"name": "Test User", "email": "test@example.com"}).
		AssertNoContent()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Test User", "email": "test@example.com", "email_verified_at": nil})
}

func TestTheVerificationStaysWhenTheEmailIsUnchanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PatchJSON("/api/settings/profile", map[string]any{"name": "Test User", "email": user.Email}).
		AssertNoContent()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).AssertNoContent()

	client.DeleteJSON("/api/settings/profile", map[string]any{"password": "password"}).AssertNoContent().AssertGuest()

	client.AssertModelMissing(&models.User{ID: user.ID})
}

func TestTheCorrectPasswordIsNeededToDeleteTheAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/api/settings/profile", map[string]any{"password": "wrong-password"}).
		AssertUnprocessable().
		AssertInvalid("password")

	client.AssertModelExists(&user)
}

func TestThePasswordCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).AssertNoContent()

	client.PutJSON("/api/settings/password", map[string]any{
		"current_password":      "password",
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertNoContent()

	client.PostJSON("/api/logout", nil).AssertNoContent()
	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "new-password"}).AssertNoContent()
}

func TestTheCurrentPasswordIsNeededToUpdateThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PutJSON("/api/settings/password", map[string]any{
		"current_password":      "wrong-password",
		"password":              "new-password",
		"password_confirmation": "new-password",
	}).AssertUnprocessable().AssertInvalid("current_password")
}
