// Package socialsessions logs Players in through a social provider.
package socialsessions

import (
	"errors"
	"net/http"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/support/signin"
)

// Create sends the Guest to the provider.
func Create(r *web.Request) *web.Response {
	provider, ok := offeredProvider(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return social.Redirect(r, provider)
}

// Store receives the Guest back from the provider.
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
	if answer := signin.Answer(r, profile); answer != nil {
		return answer
	}

	signin.Hold(r, profile)

	return web.RedirectRoute("register.social")
}

func offeredProvider(r *web.Request) (social.Provider, bool) {
	provider := social.Provider(r.PathValue("provider"))

	return provider, signin.On(r, provider)
}
