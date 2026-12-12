package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertSee(`(guest)/login/page.tsx`)
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertNoContent().
		AssertAuthenticatedAs(&user)

	client.Get("/dashboard").AssertOK()
}

func TestUsersCannotLogInWithAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "wrong-password"}).
		AssertUnprocessable().
		AssertInvalid("email").
		AssertGuest()
}

func TestLoginsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "wrong-password"}).AssertUnprocessable()
	}

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertUnprocessable().
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).AssertNoContent()

	client.PostJSON("/api/logout", nil).AssertNoContent().AssertGuest()
}

func TestLoggedInUsersAreSentAwayFromGuestPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
	client.ActingAs(&user).Get("/register").AssertRedirect("/dashboard")
}
