// Package socialsessions logs Players in through a social provider.
package socialsessions

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/support/signin"
)

func Create(r *web.Request) *web.Response {
	provider, ok := offeredProvider(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return social.Redirect(r, provider)
}

func Store(r *web.Request) *web.Response {
	provider, ok := offeredProvider(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	given, err := social.User(r, provider)
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	profile := signin.ProfileOf(given)
	found, err := actions.LogInToExistingAccount(r, profile)
	switch {
	case errors.Is(err, signin.ErrUnconfirmedEmail):
		inertia.Flash(r, "error", "Your email address isn't confirmed with that provider, so we can't sign you in with it.")

		return web.RedirectRoute("login")
	case err != nil:
		return web.Fail(err)
	case found:
		return auth.RedirectIntendedRoute("home")
	}

	signin.HoldPending(r, profile)

	return web.RedirectRoute("register.social")
}

func offeredProvider(r *web.Request) (social.Provider, bool) {
	provider := social.Provider(r.PathValue("provider"))

	return provider, signin.IsOn(r, provider)
}
