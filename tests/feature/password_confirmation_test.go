package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheConfirmPasswordPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/confirm-password").AssertOK().AssertSee(`(app)/confirm-password/page.tsx`)
}

func TestPasswordsCanBeConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/confirm-password", map[string]any{"password": "password"}).AssertNoContent()
}

func TestAWrongPasswordIsNotConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).PostJSON("/api/confirm-password", map[string]any{"password": "wrong-password"}).
		AssertUnprocessable().
		AssertInvalid("password")
}
