package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// currentPasswordForms send guess as the current password, from each form that asks for it.
var currentPasswordForms = map[string]struct {
	field string
	send  func(client *laraveltest.Client, guess string)
}{
	"change password": {"current_password", func(client *laraveltest.Client, guess string) {
		client.From("/").Put("/settings/password", passwordChange(url.Values{"current_password": {guess}}))
	}},
	"delete account": {"password", func(client *laraveltest.Client, guess string) {
		deleteAccount(client.From("/"), `{"password":"`+guess+`"}`)
	}},
}

func TestRepeatedWrongCurrentPasswordsAreSlowedDown(t *testing.T) {
	for name, form := range currentPasswordForms {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := playerWithAnAccount(client)
			client.Post("/login", login(nil))

			for range 5 {
				form.send(client, "not-the-password")
			}

			// Even the right password is refused until the wait is over, on either form...
			client.From("/").Put("/settings/password", passwordChange(nil)).
				AssertInvalidMessage("current_password", "Too many password attempts.")
			deleteAccount(client.From("/"), `{"password":"password"}`).
				AssertInvalidMessage("password", "Too many password attempts.").
				AssertAuthenticatedAs(&user)

			client.Travel(time.Minute)

			client.From("/").Put("/settings/password", passwordChange(nil)).AssertValid()
		})
	}
}

func TestTheRightCurrentPasswordClearsTheCount(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)
	client.Post("/login", login(nil))
	guess := func(times int) {
		for range times {
			currentPasswordForms["change password"].send(client, "not-the-password")
		}
	}

	guess(4)
	client.From("/").Put("/settings/password", passwordChange(nil)).AssertValid()
	guess(4)

	client.From("/").
		Put("/settings/password", passwordChange(url.Values{"current_password": {"battery-staple"}})).
		AssertValid()
}
