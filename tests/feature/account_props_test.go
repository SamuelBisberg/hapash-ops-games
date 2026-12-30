package feature_test

import (
	"testing"

	"app/tests"
)

func TestGuestsHaveNoAccountInThePageProps(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertProp("auth.user", nil)
}

func TestPagesReceiveOnlyTheSafeFieldsOfTheLoggedInAccount(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil))

	client.Get("/").
		AssertProp("auth.user.name", "Dana").
		AssertProp("auth.user.email", "dana@example.com").
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.remember_token")
}
