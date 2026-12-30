package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const oldSignInMethodsRemoved = "Your email address had never been confirmed on this Account, so we removed " +
	"its password and other ways of signing in, and logged it out everywhere else. " +
	"To set a new password, open Settings and choose Security."

// accountNobodyConfirmed is what anyone can make by signing up with dana's email address.
func accountNobodyConfirmed(client *laraveltest.Client) models.User {
	return client.Create(factories.User.State(factories.Unverified), func(u *models.User) { u.Email = "dana@example.com" })
}

func TestAConfirmedProviderEmailReachesTheAccountNobodyHadConfirmed(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	user := accountNobodyConfirmed(client)

	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").
		AssertRedirectToRoute("home").
		AssertFlash("notice", oldSignInMethodsRemoved).
		AssertAuthenticatedAs(&user)

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"password": nil, "provider": "google", "provider_id": "g-1"})
	client.AssertDatabaseMissing("users", db.Values{"email_verified_at": nil})

	// The Player stays logged in, also once the session has ended.
	client.Get("/").AssertProp("auth.user.email", "dana@example.com")
	client.Travel(longAfterTheSession)
	client.Get("/").AssertProp("auth.user.email", "dana@example.com")

	client.Post("/logout", nil)
	client.Post("/login", login(nil)).AssertGuest()
	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").AssertAuthenticatedAs(&user)

	// As the message says, a new password can be set.
	client.Put("/settings/password", firstPassword()).AssertValid()
	client.Post("/logout", nil)
	client.Post("/login", login(url.Values{"password": {"battery-staple"}})).AssertAuthenticatedAs(&user)
}

// holderProfile is what GitHub says about someone who is not dana.
func holderProfile() *social.Profile {
	return &social.Profile{ID: "gh-holder", Name: "Mallory", Email: "mallory@example.com", EmailVerified: true}
}

func signInWithGitHub(browser *laraveltest.Client) {
	browser.FakeSocial(social.GitHub, holderProfile()).Get("/auth/github/callback")
}

// previousHolders are the ways a browser can come to be logged in to an Account with
// dana's email that nobody has confirmed.
var previousHolders = map[string]func(holder *laraveltest.Client){
	"with a password": func(holder *laraveltest.Client) {
		accountNobodyConfirmed(holder)
		holder.Post("/login", login(url.Values{"remember": {"on"}})).AssertAuthenticated()
	},
	"without a password": func(holder *laraveltest.Client) {
		signInWithGitHub(holder)
		holder.Post("/register/social", url.Values{"name": {"Mallory"}})
		holder.Patch("/settings/profile", url.Values{"name": {"Mallory"}, "email": {"dana@example.com"}}).AssertValid()
	},
}

// ownershipProofs are the ways dana can show that dana@example.com is theirs.
var ownershipProofs = map[string]func(owner *laraveltest.Client){
	"by signing in with Google": func(owner *laraveltest.Client) {
		arriveFromGoogle(owner, googleProfile()).Get("/auth/google/callback").AssertAuthenticated()
	},
	"by resetting the password": func(owner *laraveltest.Client) {
		_, token := resetLink(owner)
		owner.Post("/reset-password", newPassword(token, nil)).AssertValid()
		owner.Post("/login", login(url.Values{"password": {"correct-horse"}})).AssertAuthenticated()
	},
}

func TestEarlierSessionsAndRememberCookiesStopWorking(t *testing.T) {
	for name, logIn := range previousHolders {
		for proof, prove := range ownershipProofs {
			// Only the database store can delete a user's sessions, so the others must end them too.
			for _, driver := range []string{"database", "memory"} {
				for when, afterwards := range map[string]time.Duration{
					"while sessions last": 0,
					"after sessions end":  longAfterTheSession,
				} {
					t.Run(name+"/"+proof+"/"+driver+"/"+when, func(t *testing.T) {
						holder := tests.New(t, switchedOn("google"), switchedOn("github"),
							laraveltest.Env(map[string]string{"SESSION_DRIVER": driver}))
						logIn(holder)
						holder.Get("/").AssertProp("auth.user.email", "dana@example.com")
						owner := holder.NewBrowser()

						prove(owner)
						holder.Travel(afterwards)

						holder.Get("/").AssertProp("auth.user", nil)
						if afterwards == 0 {
							owner.Get("/").AssertProp("auth.user.email", "dana@example.com")
						}
					})
				}
			}
		}
	}
}

func TestAConfirmedAccountKeepsItsSignInMethods(t *testing.T) {
	owner := tests.New(t, switchedOn("google"))
	user := playerWithAnAccount(owner)
	laptop := owner.NewBrowser()
	laptop.Post("/login", login(url.Values{"remember": {"on"}})).AssertAuthenticated()

	arriveFromGoogle(owner, googleProfile()).Get("/auth/google/callback").
		AssertRedirectToRoute("home").
		AssertFlashMissing("notice").
		AssertAuthenticatedAs(&user)

	owner.AssertDatabaseHas("users", db.Values{"provider": "google", "provider_id": "g-1"})
	laptop.Get("/").AssertProp("auth.user.email", "dana@example.com")
	laptop.Travel(longAfterTheSession)
	laptop.Get("/").AssertProp("auth.user.email", "dana@example.com")
	owner.Post("/logout", nil)
	owner.Post("/login", login(nil)).AssertAuthenticatedAs(&user)
}

func TestAConfirmedAccountKeepsTheProviderItAlreadyHas(t *testing.T) {
	client := tests.New(t, switchedOn("google"), switchedOn("github"))
	user := client.Create(factories.User, func(u *models.User) {
		u.Email = "dana@example.com"
		u.Password = nil
		u.Provider = new(social.GitHub)
		u.ProviderID = new("gh-dana")
	})

	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("users", db.Values{"provider": "github", "provider_id": "gh-dana"})
}

// A request reads the Account before it writes to it, and whoever sends one can hold it
// open meanwhile. ActingAs with what was read before the link is such a request.
func TestARequestInFlightDuringTheLinkChangesNothing(t *testing.T) {
	withAPassword := func(u *models.User) {}
	withoutAPassword := func(u *models.User) {
		u.Password = nil
		u.Provider = new(social.GitHub)
		u.ProviderID = new("gh-holder")
	}
	changeProfile := func(holder *laraveltest.Client) {
		holder.Patch("/settings/profile", url.Values{"name": {"Mallory"}, "email": {"mallory@example.com"}})
	}

	for name, request := range map[string]struct {
		account func(u *models.User)
		send    func(holder *laraveltest.Client)
	}{
		"profile":                    {withAPassword, changeProfile},
		"profile without a password": {withoutAPassword, changeProfile},
		"password change": {withAPassword, func(holder *laraveltest.Client) {
			holder.Put("/settings/password", passwordChange(nil))
		}},
		"setting a password": {withoutAPassword, func(holder *laraveltest.Client) {
			holder.Put("/settings/password", firstPassword())
		}},
		"deletion by password": {withAPassword, func(holder *laraveltest.Client) {
			deleteAccount(holder, `{"password":"password"}`)
		}},
		"deletion by Nickname": {withoutAPassword, func(holder *laraveltest.Client) {
			deleteAccount(holder, `{"nickname":"Mallory"}`)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			holder := tests.New(t, switchedOn("google"))
			asItWas := holder.Create(factories.User.State(factories.Unverified), func(u *models.User) {
				u.Name = "Mallory"
				u.Email = "dana@example.com"
				request.account(u)
			})
			owner := holder.NewBrowser()
			arriveFromGoogle(owner, googleProfile()).Get("/auth/google/callback")

			request.send(holder.ActingAs(&asItWas))

			holder.AssertDatabaseHas("users", db.Values{
				"name": "Mallory", "email": "dana@example.com", "password": nil, "provider_id": "g-1",
			})
			holder.AssertDatabaseMissing("users", db.Values{"email_verified_at": nil})
			owner.Get("/").AssertProp("auth.user.email", "dana@example.com")
		})
	}
}

func TestAPreviousProviderLinkStopsWorking(t *testing.T) {
	for name, previous := range map[string]struct {
		provider social.Provider
		profile  *social.Profile
	}{
		"another provider": {social.GitHub, holderProfile()},
		"the same provider": {social.Google, &social.Profile{
			ID: "g-holder", Name: "Mallory", Email: "mallory@example.com", EmailVerified: true,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t, switchedOn("google"), switchedOn("github"))
			user := client.Create(factories.User.State(factories.Unverified), func(u *models.User) {
				u.Email = "dana@example.com"
				u.Password = nil
				u.Provider = new(previous.provider)
				u.ProviderID = new(previous.profile.ID)
			})
			arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").AssertAuthenticatedAs(&user)
			client.Post("/logout", nil)

			holder := client.FakeSocial(previous.provider, previous.profile)
			holder.Get("/auth/" + string(previous.provider) + "/redirect")
			holder.Get("/auth/" + string(previous.provider) + "/callback").
				AssertRedirectToRoute("register.social").
				AssertGuest()
		})
	}
}

// A link sent to the previous holder's own address, before they gave the Account dana's.
func TestAResetLinkThePreviousHolderAlreadyHasStopsWorking(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	mails := mailtest.New(client)
	client.Create(factories.User.State(factories.Unverified), func(u *models.User) {
		u.Email = "mallory@example.com"
	})
	client.Post("/forgot-password", url.Values{"email": {"mallory@example.com"}})
	link, _ := url.Parse(mails.Queued[auth.ResetPasswordEmail]()[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Post("/login", login(url.Values{"email": {"mallory@example.com"}})).AssertAuthenticated()
	client.Patch("/settings/profile", url.Values{"name": {"Mallory"}, "email": {"dana@example.com"}}).AssertValid()

	arriveFromGoogle(client.NewBrowser(), googleProfile()).Get("/auth/google/callback").AssertAuthenticated()

	for _, email := range []string{"mallory@example.com", "dana@example.com"} {
		client.Post("/reset-password", newPassword(token, url.Values{"email": {email}})).
			AssertInvalidMessage("email", "This password reset token is invalid.")
	}
	client.AssertDatabaseHas("users", db.Values{"email": "dana@example.com", "password": nil})
}
