package signin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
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
// to the Account linked to it or, failing that, to the one with its email, and refuses
// an email the provider hasn't confirmed. It returns nil when an Account may be made.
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

	owned, err := linkByEmail(r, profile)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return web.Fail(err)
	}

	return LogIn(r, &owned)
}

// linkByEmail links profile to the Account with its email, which the provider has
// confirmed, following ADR 0001. It returns sql.ErrNoRows when there is none.
func linkByEmail(r *web.Request, profile Profile) (models.User, error) {
	var user models.User
	var removed bool

	err := db.Transaction(r, func(ctx context.Context) error {
		// The lock holds back any other write to the Account until the link is made.
		var err error
		user, err = model.Query[models.User]().WhereEq("email", profile.Email).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		removed = user.EmailVerifiedAt == nil
		link := db.Values{"provider": profile.Provider, "provider_id": profile.ID}
		switch {
		case removed:
			link["password"] = nil
			link["remember_token"] = nil
			link["email_verified_at"] = date.Now(ctx)
		case user.Provider != nil:
			// A confirmed Account loses nothing, the provider it already has included.
			return nil
		}

		return model.Update(ctx, &user, link)
	})
	if err != nil {
		return models.User{}, err
	}

	if removed {
		// Its sessions no longer work, and here they are deleted where the store can.
		r.Session().DestroyOtherSessions(user.AuthIdentifier())
		inertia.Flash(r, "notice", "Your email address had never been confirmed on this Account, so we removed "+
			"its password and other ways of signing in, and logged it out everywhere else. "+
			"To set a new password, open Settings and choose Security.")
	}

	return user, nil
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
	inertia.Flash(r, "error", message)

	return web.RedirectRoute("login")
}
