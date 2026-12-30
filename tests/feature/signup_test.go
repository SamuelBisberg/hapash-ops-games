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

func signup(with url.Values) url.Values {
	form := url.Values{
		"name":                  {"Dana"},
		"email":                 {"dana@example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}

	for field, value := range with {
		form[field] = value
	}

	return form
}

func TestAGuestSignsUpAndIsLoggedIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Signup").AssertSee("Sign up · HapashOps</title>")

	client.Post("/register", signup(nil)).
		AssertRedirectToRoute("home").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Dana", "email": "dana@example.com"})
}

func TestEmailsAreStoredLowercaseAndNicknamesTrimmed(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", signup(url.Values{"name": {"  Dana  "}, "email": {"Dana@Example.COM"}})).
		AssertValid()

	client.AssertDatabaseHas("users", db.Values{"name": "Dana", "email": "dana@example.com"})
}

func TestANicknameIsTwoToTwentyFourCharactersInAnyScript(t *testing.T) {
	for name, nickname := range map[string]string{
		"missing":                   "",
		"only spaces":               "   ",
		"one character":             "D",
		"one Hebrew character":      "ד",
		"twenty-five characters":    strings.Repeat("a", 25),
		"twenty-five in any script": strings.Repeat("ד", 25),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)

			client.Post("/register", signup(url.Values{"name": {nickname}})).
				AssertInvalid("name").
				AssertGuest()

			client.AssertDatabaseCount("users", 0)
		})
	}

	for name, nickname := range map[string]string{
		"two characters":         "דן",
		"twenty-four characters": strings.Repeat("ד", 24),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)

			client.Post("/register", signup(url.Values{"name": {nickname}})).AssertValid().AssertAuthenticated()
		})
	}
}

func TestANicknameIsTakenWhateverItsCase(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })

	client.Post("/register", signup(url.Values{"name": {"dANA"}})).
		AssertInvalidMessage("name", "This Nickname is taken.").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestAnEmailAlreadyInUseIsRefused(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Email = "dana@example.com" })

	client.Post("/register", signup(url.Values{"email": {"DANA@example.com"}})).
		AssertInvalidMessage("email", "This email is already in use. Log in instead.").
		AssertGuest()

	client.AssertDatabaseCount("users", 1)
}

func TestAPasswordIsConfirmedAndAtLeastEightCharacters(t *testing.T) {
	for name, passwords := range map[string][2]string{
		"missing":       {"", ""},
		"too short":     {"seven77", "seven77"},
		"not confirmed": {"correct-horse", "correct-house"},
		"too long":      {strings.Repeat("a", 73), strings.Repeat("a", 73)},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)

			client.Post("/register", signup(url.Values{
				"password":              {passwords[0]},
				"password_confirmation": {passwords[1]},
			})).
				AssertInvalid("password").
				AssertGuest()

			client.AssertDatabaseCount("users", 0)
		})
	}
}

func TestLoggedInPlayersAreSentFromSignupToTheHub(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	player := client.ActingAs(&user)

	player.Get("/register").AssertRedirectToRoute("home")
	player.Post("/register", signup(nil)).AssertRedirectToRoute("home")

	client.AssertDatabaseCount("users", 1)
}

func TestTheDatabaseRefusesASecondNicknameThatDiffersOnlyInCase(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })

	// Validation is bypassed, as it is for two signups that arrive at once...
	_, err := factories.User.Create(client.Context(), func(u *models.User) { u.Name = "dANA" })

	if !db.IsUniqueViolation(err) {
		t.Fatalf("want a unique violation, got %v", err)
	}
}
