package feature_test

import (
	"testing"

	"app/tests"
)

func TestAPlayerLogsOut(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil)).AssertAuthenticated()

	client.Post("/logout", nil).
		AssertRedirectToRoute("home").
		AssertGuest()

	client.Get("/").AssertProp("auth.user", nil)
}

func TestLoggingOutLeavesNothingReadableInBrowserHistory(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil))

	client.Get("/").AssertSee(`"encryptHistory":true`)

	// The first page after logout carries the instruction. The test client follows the redirect to it...
	client.Post("/logout", nil).AssertSee(`"clearHistory":true`)
}
