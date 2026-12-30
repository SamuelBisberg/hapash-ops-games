package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// googleProfile is what Google says about the Player signing in.
func googleProfile() *social.Profile {
	return &social.Profile{ID: "g-1", Name: "Dana Levi", Email: "Dana@Example.com", EmailVerified: true}
}

// arriveFromGoogle brings a Guest back from Google with profile. The client it
// returns shares its cookies with client.
func arriveFromGoogle(client *laraveltest.Client, profile *social.Profile) *laraveltest.Client {
	google := client.FakeSocial(social.Google, profile)
	google.Get("/auth/google/redirect").AssertRedirect("https://social.fake/google/authorize")

	return google
}

func TestAFirstTimeSocialPlayerChoosesANicknameBeforeTheirAccountIsCreated(t *testing.T) {
	client := tests.New(t, switchedOn("google"))

	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").
		AssertRedirectToRoute("register.social").
		AssertGuest()

	client.Get("/register/social").
		AssertInertia("auth/Nickname").
		AssertProp("nickname", "Dana Levi").
		AssertProp("email", "dana@example.com").
		AssertSee("Choose your Nickname · HapashOps</title>")
	client.AssertDatabaseCount("users", 0)

	client.Post("/register/social", url.Values{"name": {"Dana"}}).
		AssertRedirectToRoute("home").
		AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name": "Dana", "email": "dana@example.com", "password": nil, "provider": "google", "provider_id": "g-1",
	})
	client.Get("/").
		AssertProp("auth.user.name", "Dana").
		AssertPropMissing("auth.user.provider_id")
}

// playerWhoSignedUpWithGoogle creates the Account of the Player in googleProfile.
func playerWhoSignedUpWithGoogle(client *laraveltest.Client) models.User {
	return client.Create(factories.User, func(u *models.User) {
		u.Name = "Dana"
		u.Email = "dana@example.com"
		u.Password = nil
		u.Provider = new(social.Google)
		u.ProviderID = new("g-1")
	})
}

func TestAReturningPlayerIsLoggedInEvenAfterTheirEmailChangedAtTheProvider(t *testing.T) {
	for name, profile := range map[string]*social.Profile{
		"same email":              googleProfile(),
		"new email":               {ID: "g-1", Email: "dana@elsewhere.com", EmailVerified: true},
		"new email not confirmed": {ID: "g-1", Email: "dana@elsewhere.com"},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			user := playerWhoSignedUpWithGoogle(client)

			arriveFromGoogle(client, profile).Get("/auth/google/callback").
				AssertRedirectToRoute("home").
				AssertAuthenticatedAs(&user)

			client.AssertDatabaseCount("users", 1)
			client.AssertDatabaseHas("users", db.Values{"email": "dana@example.com"})
		})
	}
}

func TestSocialSignInKeepsThePlayerLoggedIn(t *testing.T) {
	for name, returning := range map[string]bool{"first time": false, "returning": true} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			if returning {
				playerWhoSignedUpWithGoogle(client)
			}

			arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")
			if !returning {
				client.Post("/register/social", url.Values{"name": {"Dana"}})
			}

			client.Travel(longAfterTheSession)

			client.Get("/").AssertProp("auth.user.email", "dana@example.com")
		})
	}
}

func TestASocialPlayerLandsOnThePageTheyWereHeadingTo(t *testing.T) {
	for name, returning := range map[string]bool{"first time": false, "returning": true} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"), withAMembersOnlyPage)
			if returning {
				playerWhoSignedUpWithGoogle(client)
			}

			client.Get("/members-only?tab=2").AssertRedirectToRoute("login")
			res := arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")
			if !returning {
				res = client.Post("/register/social", url.Values{"name": {"Dana"}})
			}

			res.AssertRedirect("/members-only?tab=2")
		})
	}
}

func TestTheNicknameStepNeedsAProfileFromAProvider(t *testing.T) {
	client := tests.New(t, switchedOn("google"))

	client.Get("/register/social").AssertRedirectToRoute("login")
	client.Post("/register/social", url.Values{"name": {"Dana"}}).
		AssertRedirectToRoute("login").
		AssertGuest()

	client.AssertDatabaseCount("users", 0)
}

func TestAProfileMakesOnlyOneAccount(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")
	client.Post("/register/social", url.Values{"name": {"Dana"}})

	client.Post("/logout", nil).AssertGuest()

	client.Get("/register/social").AssertRedirectToRoute("login")
}

func TestLeavingTheNicknameStepCreatesNothing(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")

	client.Get("/").AssertProp("auth.user", nil)

	client.AssertDatabaseCount("users", 0)
}

// Whoever sits down at this browser next must not get the Account.
func TestLeavingForTheLoginOrSignupPageForgetsTheProfile(t *testing.T) {
	for _, page := range []string{"/login", "/register"} {
		t.Run(page, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")

			client.Get(page).AssertOK()

			client.Get("/register/social").AssertRedirectToRoute("login")
			client.Post("/register/social", url.Values{"name": {"Dana"}}).AssertGuest()
			client.AssertDatabaseCount("users", 0)
		})
	}
}

func TestAProfileWaitsTenMinutesForItsNickname(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")

	client.Travel(9 * time.Minute)
	client.Get("/register/social").AssertInertia("auth/Nickname")

	client.Travel(time.Minute)
	client.Get("/register/social").AssertRedirectToRoute("login")
	client.Post("/register/social", url.Values{"name": {"Dana"}}).AssertGuest()
	client.AssertDatabaseCount("users", 0)
}

func TestTheNicknameStepFollowsTheSignupRules(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")

	client.Post("/register/social", url.Values{"name": {"dANA"}}).
		AssertInvalidMessage("name", "This Nickname is taken.").
		AssertGuest()
	client.Post("/register/social", url.Values{"name": {"D"}}).AssertInvalid("name")
	client.AssertDatabaseCount("users", 1)

	client.Post("/register/social", url.Values{"name": {"  Dani  "}}).AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "Dani", "email": "dana@example.com"})
}

func TestAProviderUsernameIsOfferedWhenThereIsNoName(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	profile := googleProfile()
	profile.Name, profile.Nickname = "", "dlevi"

	arriveFromGoogle(client, profile).Get("/auth/google/callback")

	client.Get("/register/social").AssertProp("nickname", "dlevi")
}

func TestAnUnconfirmedProviderEmailIsRefused(t *testing.T) {
	for name, exists := range map[string]bool{"no Account": false, "an Account with that email": true} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"))
			if exists {
				accountNobodyConfirmed(client)
			}
			profile := googleProfile()
			profile.EmailVerified = false

			arriveFromGoogle(client, profile).Get("/auth/google/callback").
				AssertRedirectToRoute("login").
				AssertFlash("error", "Your email address isn't confirmed with that provider, so we can't sign you in with it.").
				AssertGuest()

			client.Get("/register/social").AssertRedirectToRoute("login")
			if exists {
				client.AssertDatabaseHas("users", db.Values{"provider": nil, "email_verified_at": nil})
				client.Post("/login", login(nil)).AssertAuthenticated()
			}
		})
	}
}

func TestAnEmailTakenDuringTheNicknameStepReachesThatAccount(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback")

	user := accountNobodyConfirmed(client)

	client.Post("/register/social", url.Values{"name": {"Dana"}}).
		AssertRedirectToRoute("home").
		AssertFlash("notice", oldSignInMethodsRemoved).
		AssertAuthenticatedAs(&user)
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"provider_id": "g-1", "password": nil})
}

func TestCancellingAtTheProviderReturnsToLogin(t *testing.T) {
	client := tests.New(t, switchedOn("google"))

	client.FakeSocialDenied(social.Google).Get("/auth/google/callback").
		AssertRedirectToRoute("login").
		AssertOK().
		AssertInertia("auth/Login").
		AssertGuest()

	client.AssertDatabaseCount("users", 0)
}

func TestLoggedInPlayersAreSentFromSocialSignInToTheHub(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	user := client.Create(factories.User)
	player := client.ActingAs(&user)

	for _, page := range []string{"/auth/google/redirect", "/auth/google/callback", "/register/social"} {
		player.Get(page).AssertRedirectToRoute("home")
	}
}

func TestAnAccountWithoutAPasswordCannotLogInWithOne(t *testing.T) {
	client := tests.New(t)
	playerWhoSignedUpWithGoogle(client)

	client.Post("/login", login(nil)).
		AssertInvalidMessage("email", "These credentials do not match our records.").
		AssertGuest()
	client.Post("/login", login(url.Values{"password": {""}})).
		AssertInvalid("password").
		AssertGuest()
	// What its sessions are tied to instead of a password.
	client.Post("/login", login(url.Values{"password": {"google:g-1"}})).AssertGuest()
}

func TestAPasswordResetGivesASocialPlayerAPasswordAndKeepsTheirProvider(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	user := playerWhoSignedUpWithGoogle(client)
	_, token := resetLink(client)

	client.Post("/reset-password", newPassword(token, nil)).AssertRedirectToRoute("login")

	client.Post("/login", login(url.Values{"password": {"correct-horse"}})).AssertAuthenticatedAs(&user)
	client.Get("/").AssertProp("auth.has_password", true)
	client.Post("/logout", nil)
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").AssertAuthenticatedAs(&user)
}
