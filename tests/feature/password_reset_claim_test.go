package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

const resetRemovedTheProviderLink = "Your password has been reset. Log in with your new one. " +
	"Your email address had never been confirmed on this Account, so we also removed " +
	"the social sign-in that was linked to it."

func TestAPasswordResetRemovesTheProviderLinkOfAnAccountNobodyHadConfirmed(t *testing.T) {
	holder := tests.New(t, switchedOn("github"), laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	previousHolders["without a password"](holder)
	owner := holder.NewBrowser()
	_, token := resetLink(owner)

	owner.Post("/reset-password", newPassword(token, nil)).
		AssertRedirectToRoute("login").
		AssertFlash("status", resetRemovedTheProviderLink)

	holder.Get("/").AssertProp("auth.user", nil)
	signInWithGitHub(holder)
	holder.Get("/").AssertProp("auth.user", nil)
	holder.AssertDatabaseHas("users", db.Values{"email": "dana@example.com", "provider": nil, "provider_id": nil})
	holder.AssertDatabaseMissing("users", db.Values{"email_verified_at": nil})
	owner.Post("/login", login(url.Values{"password": {"correct-horse"}})).AssertAuthenticated()
}

func TestAPasswordResetConfirmsTheEmailSoThatASocialSignInKeepsTheNewPassword(t *testing.T) {
	client := tests.New(t, switchedOn("google"))
	user := accountNobodyConfirmed(client)
	_, token := resetLink(client)

	client.Post("/reset-password", newPassword(token, nil)).
		AssertFlash("status", "Your password has been reset. Log in with your new one.")

	arriveFromGoogle(client, googleProfile()).Get("/auth/google/callback").
		AssertFlashMissing("notice").
		AssertAuthenticatedAs(&user)
	client.Post("/logout", nil)
	client.Post("/login", login(url.Values{"password": {"correct-horse"}})).AssertAuthenticatedAs(&user)
}
