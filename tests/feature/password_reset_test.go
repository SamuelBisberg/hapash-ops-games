package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const resetRequested = "If that email has an account, we've sent it a reset link."

func TestAResetRequestAnswersTheSameWhetherOrNotTheEmailHasAnAccount(t *testing.T) {
	for name, request := range map[string]struct {
		email string
		links int
	}{
		"known email":                   {email: "dana@example.com", links: 1},
		"known email in other capitals": {email: "Dana@Example.COM", links: 1},
		"unknown email":                 {email: "nobody@example.com", links: 0},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			mails := mailtest.New(client)
			playerWithAnAccount(client)

			client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")

			client.Post("/forgot-password", url.Values{"email": {request.email}}).
				AssertRedirectToRoute("password.request").
				AssertValid().
				AssertFlash("status", resetRequested)

			mails.AssertQueuedTimes[auth.ResetPasswordEmail](request.links)
		})
	}
}

// resetLink asks for a reset link as dana and returns the one the email carries.
func resetLink(client *laraveltest.Client) (link, token string) {
	mails := mailtest.New(client)
	client.Post("/forgot-password", url.Values{"email": {"dana@example.com"}})

	emails := mails.Queued[auth.ResetPasswordEmail]()
	parsed, _ := url.Parse(emails[len(emails)-1].Mailable.URL)

	return parsed.RequestURI(), strings.TrimPrefix(parsed.Path, "/reset-password/")
}

func TestAResetLinkOpensAFormForTheNewPassword(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)
	link, token := resetLink(client)

	client.Get(link).
		AssertOK().
		AssertInertia("auth/ResetPassword").
		AssertProp("token", token).
		AssertProp("email", "dana@example.com")
}

func newPassword(token string, with url.Values) url.Values {
	form := url.Values{
		"token":                 {token},
		"email":                 {"dana@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}

	for field, value := range with {
		form[field] = value
	}

	return form
}

func TestAPlayerResetsTheirPasswordThenLogsInWithIt(t *testing.T) {
	client := tests.New(t)
	user := playerWithAnAccount(client)
	_, token := resetLink(client)

	client.Post("/reset-password", newPassword(token, nil)).
		AssertRedirectToRoute("login").
		AssertFlash("status", "Your password has been reset. Log in with your new one.").
		AssertGuest()

	client.Post("/login", login(nil)).AssertGuest()
	client.Post("/login", login(url.Values{"password": {"correct-horse"}})).AssertAuthenticatedAs(&user)
}

func TestABadUsedOrExpiredResetLinkIsShownAsInvalid(t *testing.T) {
	for name, spoil := range map[string]func(client *laraveltest.Client, link, token string) string{
		"made-up token": func(_ *laraveltest.Client, link, token string) string {
			return strings.Replace(link, token, "made-up", 1)
		},
		"someone else's email": func(client *laraveltest.Client, link, _ string) string {
			client.Create(factories.User, func(u *models.User) { u.Email = "noam@example.com" })

			return strings.Replace(link, "dana", "noam", 1)
		},
		"used": func(client *laraveltest.Client, link, token string) string {
			client.Post("/reset-password", newPassword(token, nil))

			return link
		},
		"expired": func(client *laraveltest.Client, link, _ string) string {
			client.Travel(time.Hour + time.Minute)

			return link
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			playerWithAnAccount(client)
			link, token := resetLink(client)

			client.Get(spoil(client, link, token)).
				AssertOK().
				AssertInertia("auth/ResetLinkInvalid")
		})
	}
}

func TestABadTokenResetsNothing(t *testing.T) {
	client := tests.New(t)
	user := playerWithAnAccount(client)
	resetLink(client)

	client.Post("/reset-password", newPassword("made-up", nil)).
		AssertInvalidMessage("email", "This password reset token is invalid.").
		AssertGuest()

	client.Post("/login", login(nil)).AssertAuthenticatedAs(&user)
}

func TestOneInboxGetsOneResetLinkAMinute(t *testing.T) {
	client := tests.New(t)
	mails := mailtest.New(client)
	playerWithAnAccount(client)
	ask := url.Values{"email": {"dana@example.com"}}

	client.Post("/forgot-password", ask)
	client.Post("/forgot-password", ask).AssertFlash("status", resetRequested)
	mails.AssertQueuedTimes[auth.ResetPasswordEmail](1)

	client.Travel(time.Minute)

	client.Post("/forgot-password", ask)
	mails.AssertQueuedTimes[auth.ResetPasswordEmail](2)
}

func TestRepeatedResetRequestsFromOneClientAreSlowedDown(t *testing.T) {
	client := tests.New(t)
	mails := mailtest.New(client)
	playerWithAnAccount(client)

	for i := range 5 {
		client.Post("/forgot-password", url.Values{"email": {fmt.Sprintf("nobody%d@example.com", i)}}).AssertValid()
	}

	client.Post("/forgot-password", url.Values{"email": {"dana@example.com"}}).
		AssertInvalid("email").
		AssertSee("Too many requests. Please try again in")
	mails.AssertNotSent[auth.ResetPasswordEmail]()

	client.Travel(time.Minute)

	client.Post("/forgot-password", url.Values{"email": {"dana@example.com"}}).AssertValid()
	mails.AssertQueuedTimes[auth.ResetPasswordEmail](1)
}

func TestAResetPasswordFollowsTheSameRulesAsSignup(t *testing.T) {
	client := tests.New(t)
	user := playerWithAnAccount(client)
	_, token := resetLink(client)

	client.Post("/reset-password", newPassword(token, url.Values{"password_confirmation": {"correct-house"}})).
		AssertInvalid("password")

	client.Post("/login", login(nil)).AssertAuthenticatedAs(&user)
}

func TestLoggedInPlayersAreSentFromPasswordResetToTheHub(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	player := client.ActingAs(&user)

	player.Get("/forgot-password").AssertRedirectToRoute("home")
	player.Get("/reset-password/any-token").AssertRedirectToRoute("home")
}
