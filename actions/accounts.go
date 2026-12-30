// Package actions holds what the app does that is more than one query.
package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/signin"
)

// LogInToExistingAccount logs the Player in to the Account linked to profile or,
// failing that, to the one with its email. It reports false, with no error, when there
// is neither and an Account may be made. It refuses an email the provider hasn't
// confirmed with [signin.ErrUnconfirmedEmail].
func LogInToExistingAccount(r *web.Request, profile signin.Profile) (bool, error) {
	linked, err := model.Query[models.User]().
		WhereEq("provider", profile.Provider).
		WhereEq("provider_id", profile.ID).
		First(r)
	if err == nil {
		return true, LogInFromProvider(r, &linked)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("finding the Account linked to a profile: %w", err)
	}

	if profile.Email == "" {
		signin.ForgetPending(r)

		return false, signin.ErrUnconfirmedEmail
	}

	owned, err := linkByEmail(r, profile)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("linking a profile by its email: %w", err)
	}

	return true, LogInFromProvider(r, &owned)
}

// LogInFromProvider keeps the Player logged in, as "remember me" does.
func LogInFromProvider(r *web.Request, user *models.User) error {
	signin.ForgetPending(r)

	if err := auth.Login(r, user, true); err != nil {
		return fmt.Errorf("logging in from a provider: %w", err)
	}

	return nil
}

// DeleteAccount deletes the Account. Its records are kept, but no longer say whose they were.
func DeleteAccount(ctx context.Context, user *models.User) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// Locked first, so no record of this Account is made while they are renamed...
		_, err := models.AsLoaded(user).LockForUpdate().First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		// Listed before the records are unlinked: the Rooms in use that show them.
		rooms, err := roomsOf(ctx, user.ID)
		if err != nil {
			return err
		}

		// Renamed before the delete, which unlinks them...
		_, err = model.Query[models.MatchPlayer]().
			WhereEq("user_id", user.ID).
			Update(ctx, db.Values{"user_id": nil, "nickname": models.DeletedPlayer})
		if err != nil {
			return err
		}

		// Out of their Rooms too, each of which passes the Host role on when next looked at...
		_, err = model.Query[models.RoomPlayer]().
			WhereEq("user_id", user.ID).
			WhereIn("status", inOrWaiting).
			Update(ctx, db.Values{"status": models.RoomLeft})
		if err != nil {
			return err
		}
		_, err = model.Query[models.RoomPlayer]().
			WhereEq("user_id", user.ID).
			Update(ctx, db.Values{"user_id": nil, "nickname": models.DeletedPlayer})
		if err != nil {
			return err
		}

		if _, err = models.AsLoaded(user).Delete(ctx); err != nil {
			return err
		}

		for _, room := range rooms {
			if err := roomChanged(ctx, room.ID); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("deleting an Account: %w", err)
	}

	return nil
}

// roomsOf lists the Rooms still in use that the Account has a place in, or had one.
func roomsOf(ctx context.Context, userID int64) ([]models.Room, error) {
	return model.Query[models.Room]().
		WhereNull("closed_at").
		Where("last_activity_at", ">", date.Now(ctx).Add(-closesAfter)).
		WhereRaw("exists (select 1 from room_players where room_players.room_id = rooms.id and room_players.user_id = ?)", userID).
		Get(ctx)
}

// ResetPassword sets a new password from a reset link. Following the link proves the
// Player owns the Account's email. Where nobody had confirmed it, its provider link is
// removed, as ADR 0001 says, and unlinked reports that there was one.
func ResetPassword(r *web.Request, email, token, password string) (unlinked bool, err error) {
	err = db.Transaction(r, func(ctx context.Context) error {
		// Locked first, so the Account can't move to another email during the reset...
		_, err := model.Query[models.User]().WhereEq("email", email).LockForUpdate().First(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		user, err := auth.ResetPassword[models.User](r.WithContext(ctx), email, token, password)
		if err != nil {
			return err
		}
		if user.EmailVerifiedAt != nil {
			return nil
		}

		unlinked = user.Provider != nil

		return claim(ctx, user, db.Values{"password": user.Password})
	})
	if err != nil {
		return false, fmt.Errorf("resetting a password: %w", err)
	}

	return unlinked, nil
}

// linkByEmail links profile to the Account with its email, which the provider has
// confirmed, following ADR 0001. It returns sql.ErrNoRows when there is none.
func linkByEmail(r *web.Request, profile signin.Profile) (models.User, error) {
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
			return claim(ctx, &user, link)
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

// claim hands an Account nobody had confirmed to whoever has now proven they own its
// email, who may not be who made it: the only sign-in methods it keeps are theirs.
func claim(ctx context.Context, user *models.User, theirs db.Values) error {
	changes := db.Values{
		"password":          nil,
		"provider":          nil,
		"provider_id":       nil,
		"remember_token":    nil,
		"email_verified_at": date.Now(ctx),
	}
	maps.Copy(changes, theirs)

	return model.Update(ctx, user, changes)
}
