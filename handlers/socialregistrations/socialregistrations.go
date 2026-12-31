// Package socialregistrations creates the Account of a Player who arrived through a
// social provider, once they have chosen a Nickname.
package socialregistrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/support/guest"
	"app/support/signin"
)

type ChosenNickname struct {
	Name string `json:"name"`
}

func (f *ChosenNickname) Rules() validation.Rules {
	return validation.For(f, rules.Nickname(&f.Name, nil))
}

func Create(r *web.Request) *web.Response {
	profile, ok := signin.Pending(r)
	if !ok {
		return web.RedirectRoute("login")
	}

	return inertia.Render("auth/Nickname", inertia.Props{"nickname": profile.Name, "email": profile.Email})
}

func Store(r *web.Request) *web.Response {
	profile, ok := signin.Pending(r)
	if !ok {
		return web.RedirectRoute("login")
	}

	// An Account may have appeared since the Player came back from the provider...
	found, err := actions.LogInToExistingAccount(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if found {
		return auth.RedirectIntendedRoute("home")
	}

	form, err := r.Validate[ChosenNickname]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user := models.User{
		Name:            form.Name,
		Email:           profile.Email,
		EmailVerifiedAt: &now,
		Provider:        &profile.Provider,
		ProviderID:      &profile.ID,
		Avatar:          guest.Avatar(r),
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(rules.UserWriteError(err, nil))
	}

	if err := actions.LogInFromProvider(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "choose_avatar", true)

	return auth.RedirectIntendedRoute("home")
}
