package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

// logInWithGoogle signs client in as a Player whose Account has no password.
func logInWithGoogle(client *laraveltest.Client) models.User {
	user := playerWhoSignedUpWithGoogle(client)
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").AssertAuthenticatedAs(&user)

	return user
}

// firstPassword is what the form for an Account without a password sends.
func firstPassword() url.Values {
	return url.Values{"password": {"battery-staple"}, "password_confirmation": {"battery-staple"}}
}

func TestAPlayerWithoutAPasswordSetsOne(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	user := logInWithGoogle(client)

	client.From("/").
		Put("/settings/password", firstPassword()).
		AssertRedirect("/").
		AssertFlash("status", "Password set.")

	client.Post("/logout", nil)
	client.Post("/login", login(url.Values{"password": {"battery-staple"}})).AssertAuthenticatedAs(&user)
}

func TestSecurityKnowsWhetherThereIsAPasswordToChange(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	logInWithGoogle(client)

	client.Get("/").AssertProp("auth.has_password", false)

	client.Put("/settings/password", firstPassword()).AssertValid()

	client.Get("/").AssertProp("auth.has_password", true)
	client.Put("/settings/password", firstPassword()).AssertInvalid("current_password")
}

func TestAPlayerWithoutAPasswordDeletesTheirAccountByTypingTheirNickname(t *testing.T) {
	for name, body := range map[string]string{
		"as written": `{"nickname":"Dana"}`,
		// No two Nicknames differ only in case, so case doesn't matter here either.
		"in another case": `{"nickname":" dANA "}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			user := logInWithGoogle(client)

			deleteAccount(client, body).
				AssertRedirectToRoute("home").
				AssertGuest()

			client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
		})
	}
}

func TestAnAccountWithoutAPasswordIsNotDeletedWithoutItsNickname(t *testing.T) {
	for name, body := range map[string]string{
		"another name": `{"nickname":"Dani"}`,
		"empty":        `{"nickname":""}`,
		"nothing":      `{}`,
		"a password":   `{"password":"password"}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			user := logInWithGoogle(client)

			deleteAccount(client.From("/"), body).
				AssertRedirect("/").
				AssertInvalid("nickname").
				AssertAuthenticatedAs(&user)

			client.AssertDatabaseHas("users", db.Values{"id": user.ID})
		})
	}
}

// The other devices are signed in with Google too, and remembered.
func TestSettingAPasswordLogsOutOnlyTheOtherDevices(t *testing.T) {
	for name, afterwards := range map[string]time.Duration{
		"while sessions last": 0,
		"after sessions end":  longAfterTheSession,
	} {
		t.Run(name, func(t *testing.T) {
			thisDevice := tests.New(t, switchedOn("google"))
			otherDevice := thisDevice.NewBrowser()
			logInWithGoogle(thisDevice)
			arriveFromGoogle(otherDevice, googleProfile()).Get("/auth/google/callback").AssertAuthenticated()

			thisDevice.Put("/settings/password", firstPassword()).AssertValid()
			thisDevice.Travel(afterwards)

			thisDevice.Get("/").AssertProp("auth.user.email", "dana@example.com")
			otherDevice.Get("/").AssertProp("auth.user", nil)
		})
	}
}
