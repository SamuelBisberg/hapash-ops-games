package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"app/tests"
)

// passwordChange is filled in for the Account that playerWithAnAccount creates.
func passwordChange(with url.Values) url.Values {
	form := url.Values{
		"current_password":      {"password"},
		"password":              {"battery-staple"},
		"password_confirmation": {"battery-staple"},
	}

	for field, value := range with {
		form[field] = value
	}

	return form
}

func TestAPlayerChangesTheirPassword(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)
	client.Post("/login", login(nil))

	client.From("/").
		Put("/settings/password", passwordChange(nil)).
		AssertRedirect("/").
		AssertFlash("status", "Password changed.")

	client.Post("/logout", nil)
	client.Post("/login", login(nil)).AssertGuest()
	client.Post("/login", login(url.Values{"password": {"battery-staple"}})).AssertAuthenticated()
}

func TestAPasswordChangeLogsOutOnlyTheOtherDevices(t *testing.T) {
	for name, afterwards := range map[string]time.Duration{
		"while sessions last": 0,
		// A remembered device logs itself back in unless its remember cookie ended too.
		"after sessions end": longAfterTheSession,
	} {
		t.Run(name, func(t *testing.T) {
			thisDevice := tests.New(t)
			playerWithAnAccount(thisDevice)
			otherDevice := thisDevice.NewBrowser()
			thisDevice.Post("/login", login(url.Values{"remember": {"on"}}))
			otherDevice.Post("/login", login(url.Values{"remember": {"on"}}))

			thisDevice.Put("/settings/password", passwordChange(nil)).AssertValid()
			thisDevice.Travel(afterwards)

			thisDevice.Get("/").AssertProp("auth.user.email", "dana@example.com")
			otherDevice.Get("/").AssertProp("auth.user", nil)
		})
	}
}

func TestAPasswordChangeThatBreaksTheRulesChangesNothing(t *testing.T) {
	for name, attempt := range map[string]struct {
		with           url.Values
		field, message string
	}{
		"current password missing": {url.Values{"current_password": {""}}, "current_password", ""},
		"current password wrong": {
			url.Values{"current_password": {"not-the-password"}},
			"current_password", "The password is incorrect.",
		},
		"new password missing":   {url.Values{"password": {""}, "password_confirmation": {""}}, "password", ""},
		"new password too short": {url.Values{"password": {"seven77"}, "password_confirmation": {"seven77"}}, "password", ""},
		"new password too long": {
			url.Values{"password": {strings.Repeat("a", 73)}, "password_confirmation": {strings.Repeat("a", 73)}},
			"password", "",
		},
		"new password not confirmed": {url.Values{"password_confirmation": {"battery-stapler"}}, "password", ""},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			playerWithAnAccount(client)
			client.Post("/login", login(nil))

			res := client.From("/").
				Put("/settings/password", passwordChange(attempt.with)).
				AssertRedirect("/").
				AssertInvalid(attempt.field)
			if attempt.message != "" {
				res.AssertInvalidMessage(attempt.field, attempt.message)
			}

			client.Post("/logout", nil)
			client.Post("/login", login(nil)).AssertAuthenticated()
		})
	}
}

func TestGuestsCannotChangeAPassword(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)

	client.Put("/settings/password", passwordChange(nil)).AssertRedirectToRoute("login")

	client.Post("/login", login(nil)).AssertAuthenticated()
}
