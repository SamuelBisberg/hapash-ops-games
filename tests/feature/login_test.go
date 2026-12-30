package feature_test

import (
	"net/url"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// playerWithAnAccount creates the Account that login's forms are filled in for.
func playerWithAnAccount(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(u *models.User) { u.Email = "dana@example.com" })
}

func login(with url.Values) url.Values {
	form := url.Values{
		"email":    {"dana@example.com"},
		"password": {"password"},
	}

	for field, value := range with {
		form[field] = value
	}

	return form
}

func TestAPlayerLogsInHoweverTheyCapitaliseTheirEmail(t *testing.T) {
	client := tests.New(t)
	user := playerWithAnAccount(client)

	client.Get("/login").AssertOK().AssertInertia("auth/Login").AssertSee("Log in · HapashOps</title>")

	client.Post("/login", login(url.Values{"email": {"Dana@Example.COM"}})).
		AssertRedirectToRoute("home").
		AssertAuthenticatedAs(&user)
}

// longAfterTheSession is past the lifetime of a session nobody has used.
const longAfterTheSession = 24 * time.Hour

func TestARememberedPlayerStaysLoggedInAfterTheirSessionEnds(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)

	client.Post("/login", login(url.Values{"remember": {"on"}})).AssertCookiePresent("remember_web")

	client.Travel(longAfterTheSession)

	client.Get("/").AssertProp("auth.user.email", "dana@example.com")
}

func TestAPlayerWhoIsNotRememberedIsLoggedOutWhenTheirSessionEnds(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)

	client.Post("/login", login(nil)).AssertAuthenticated()

	client.Travel(longAfterTheSession)

	client.Get("/").AssertProp("auth.user", nil)
}

func TestWrongDetailsDoNotSayWhichPartWasWrong(t *testing.T) {
	for name, wrong := range map[string]url.Values{
		"wrong password": {"password": {"not-the-password"}},
		"unknown email":  {"email": {"nobody@example.com"}},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			playerWithAnAccount(client)

			client.Post("/login", login(wrong)).
				AssertInvalidMessage("email", "These credentials do not match our records.").
				AssertValid("password").
				AssertGuest()
		})
	}
}

func TestRepeatedFailedLoginsAreSlowedDown(t *testing.T) {
	client := tests.New(t)
	playerWithAnAccount(client)

	for range 5 {
		client.Post("/login", login(url.Values{"password": {"not-the-password"}}))
	}

	// Even the right password is refused until the wait is over...
	client.Post("/login", login(nil)).
		AssertInvalidMessage("email", "Too many login attempts.").
		AssertGuest()

	client.Travel(time.Minute)

	client.Post("/login", login(nil)).AssertAuthenticated()
}

func TestLoggedInPlayersAreSentFromLoginToTheHub(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	player := client.ActingAs(&user)

	player.Get("/login").AssertRedirectToRoute("home")
	player.Post("/login", login(nil)).AssertRedirectToRoute("home")
}

// withAMembersOnlyPage adds a page that needs login, as the app has none to head to yet.
var withAMembersOnlyPage = laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
	appRoutes := options.Routes.Web

	options.Routes.Web = func(route *routing.Router, cfg *config.Config) {
		appRoutes(route, cfg)

		route.Get("/members-only", func(*web.Request) *web.Response {
			return web.NoContent()
		}).Middleware(auth.Authenticate{})
	}
})

func TestAPlayerLandsOnThePageTheyWereHeadingTo(t *testing.T) {
	client := tests.New(t, withAMembersOnlyPage)
	playerWithAnAccount(client)

	client.Get("/members-only?tab=2").AssertRedirectToRoute("login")

	client.Post("/login", login(nil)).AssertRedirect("/members-only?tab=2")
}
