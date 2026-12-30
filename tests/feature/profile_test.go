package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func profile(name, email string) url.Values {
	return url.Values{"name": {name}, "email": {email}}
}

func TestAPlayerChangesTheirNicknameAndEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/").
		Patch("/settings/profile", profile("Noa", "noa@example.com")).
		AssertRedirect("/").
		AssertFlash("status", "Profile saved.")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Noa", "email": "noa@example.com"})
}

func TestAChangedEmailIsStoredLowercaseAndUnconfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).
		Patch("/settings/profile", profile(user.Name, "Noa@Example.COM")).
		AssertValid()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "noa@example.com", "email_verified_at": nil})
}

func TestAnUnchangedEmailStaysConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Email = "dana@example.com" })

	client.ActingAs(&user).
		Patch("/settings/profile", profile("Noa", "DANA@example.com")).
		AssertValid()

	client.AssertDatabaseHas("users", db.Values{"name": "Noa", "email_verified_at": *user.EmailVerifiedAt})
}

func TestAPlayerKeepsTheirNicknameOrChangesOnlyItsCapitals(t *testing.T) {
	for _, nickname := range []string{"Dana", "DANA"} {
		t.Run(nickname, func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })

			client.ActingAs(&user).
				Patch("/settings/profile", profile(nickname, user.Email)).
				AssertValid()

			client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": nickname})
		})
	}
}

func TestAProfileThatBreaksTheSignupRulesIsNotSaved(t *testing.T) {
	for name, attempt := range map[string]struct{ nickname, email, field, message string }{
		"nickname taken in another case": {"mAYA", "dana@example.com", "name", "This Nickname is taken."},
		"nickname too short":             {"D", "dana@example.com", "name", ""},
		"nickname too long":              {strings.Repeat("ד", 25), "dana@example.com", "name", ""},
		"nickname missing":               {"", "dana@example.com", "name", ""},
		"email in use":                   {"Dana", "MAYA@example.com", "email", "This email is already in use."},
		"not an email":                   {"Dana", "dana", "email", ""},
		"email missing":                  {"Dana", "", "email", ""},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			client.Create(factories.User, func(u *models.User) { u.Name, u.Email = "Maya", "maya@example.com" })
			user := client.Create(factories.User, func(u *models.User) { u.Name, u.Email = "Dana", "dana@example.com" })

			res := client.ActingAs(&user).From("/").
				Patch("/settings/profile", profile(attempt.nickname, attempt.email)).
				AssertRedirect("/").
				AssertInvalid(attempt.field)
			if attempt.message != "" {
				res.AssertInvalidMessage(attempt.field, attempt.message)
			}

			client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Dana", "email": "dana@example.com"})
		})
	}
}

func TestALoggedInPlayerIsNotToldToLogInWhenAnEmailIsInUse(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "maya@example.com" })
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/").
		Patch("/settings/profile", profile(user.Name, "maya@example.com")).
		AssertProp("errors.email", "This email is already in use.")
}

func TestGuestsCannotChangeAProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })

	// There is no login route to send Guests to yet, so they are refused outright.
	client.Patch("/settings/profile", profile("Noa", "noa@example.com")).AssertUnauthorized()

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Dana", "email": user.Email})
}
