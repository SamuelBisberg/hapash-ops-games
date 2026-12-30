package signin

import (
	"cmp"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Profile is who a provider says the Player is.
type Profile struct {
	Provider social.Provider `json:"provider"`
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	// Email is lowercase, and empty unless the provider confirmed it.
	Email string `json:"email"`
}

func ProfileOf(profile *social.Profile) Profile {
	return Profile{
		Provider: profile.Provider,
		ID:       profile.ID,
		Name:     cmp.Or(profile.Name, profile.Nickname),
		Email:    strings.ToLower(profile.VerifiedEmail()),
	}
}

// pendingKey holds, in the session, the profile of a Player who has yet to choose a
// Nickname. Nothing is stored anywhere else until they do.
const pendingKey = "signin.pending"

func Hold(r *web.Request, profile Profile) {
	r.Session().Put(pendingKey, profile)
}

func Pending(r *web.Request) (Profile, bool) {
	return r.Session().Value[Profile](pendingKey)
}

// Answer responds to a profile that must not get a new Account: it logs the Player in
// to the Account linked to it, or refuses it. It returns nil when an Account may be made.
func Answer(r *web.Request, profile Profile) *web.Response {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(r)
	if err == nil {
		return LogIn(r, &linked)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	if profile.Email == "" {
		return refuse(r, "Your email address isn't confirmed with that provider, so we can't sign you in with it.")
	}

	taken, err := model.Query[models.User]().WhereEq("email", profile.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return refuse(r, "There is already an Account with this email. Log in with your password.")
	}

	return nil
}

// LogIn keeps the Player logged in, as "remember me" does.
func LogIn(r *web.Request, user *models.User) *web.Response {
	r.Session().Forget(pendingKey)

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("home")
}

func refuse(r *web.Request, message string) *web.Response {
	r.Session().Forget(pendingKey)
	inertia.Flash(r, "status", message)

	return web.RedirectRoute("login")
}
