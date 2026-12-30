package feature_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// deleteAccount sends what the confirmation form does: a DELETE with a JSON body, which
// client.Delete can't carry.
func deleteAccount(client *laraveltest.Client, body string) *webtest.Response {
	request := httptest.NewRequest(http.MethodDelete, "/settings/account", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return client.Do(request)
}

func TestAPlayerDeletesTheirAccountAndLandsOnTheHubAsAGuest(t *testing.T) {
	client := tests.New(t)
	user := playerWithAnAccount(client)
	client.Post("/login", login(nil))

	deleteAccount(client, `{"password":"password"}`).
		AssertRedirectToRoute("home").
		AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}

func TestADeletedAccountsNicknameAndEmailAreFreeAgain(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil))

	deleteAccount(client, `{"password":"correct-horse"}`).AssertGuest()

	client.Post("/register", signup(nil)).
		AssertValid().
		AssertAuthenticated()
}

func TestDeletingAnAccountLeavesNothingReadableInBrowserHistory(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil))

	deleteAccount(client, `{"password":"correct-horse"}`).AssertSee(`"clearHistory":true`)
}

func TestGuestsCannotDeleteAnAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	deleteAccount(client, `{"password":"password"}`).AssertRedirectToRoute("login")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestAnAccountIsNotDeletedWithoutTheRightPassword(t *testing.T) {
	for name, attempt := range map[string]string{
		"wrong password": `{"password":"not-the-password"}`,
		"empty password": `{"password":""}`,
		"no password":    `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			user := playerWithAnAccount(client)
			client.Post("/login", login(nil))

			deleteAccount(client.From("/"), attempt).
				AssertRedirect("/").
				AssertInvalid("password").
				AssertAuthenticatedAs(&user)

			client.AssertDatabaseHas("users", db.Values{"id": user.ID})
		})
	}
}

func TestAnAccountWithAPasswordIsNotDeletedByTypingItsNickname(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) {
		u.Name = "Dana"
		u.Email = "dana@example.com"
	})
	client.Post("/login", login(nil))

	deleteAccount(client, `{"nickname":"Dana"}`).
		AssertInvalid("password").
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}
