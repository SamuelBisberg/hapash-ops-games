package models

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

// DeletedPlayer is the Nickname left on the records of a deleted Account. Nobody can take it.
const DeletedPlayer = "Deleted Player"

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	// Password is nil for an Account that was created through a social provider.
	Password      *string          `json:"-"`
	RememberToken *string          `json:"-"`
	Provider      *social.Provider `json:"-"`
	ProviderID    *string          `json:"-"`
	// Avatar is the slug of the Account's Avatar.
	Avatar    *string   `json:"avatar"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword is what a session and a remember cookie are tied to: they stop working
// when it changes. Without a password the provider link stands in, so that replacing
// the link ends them too. That is no password hash, so no password matches it.
func (u User) AuthPassword() string {
	switch {
	case u.Password != nil:
		return *u.Password
	case u.Provider != nil && u.ProviderID != nil:
		return string(*u.Provider) + ":" + *u.ProviderID
	default:
		return ""
	}
}

func (u User) HasPassword() bool {
	return u.Password != nil
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// AsLoaded queries user only while the Account has the sign-in methods it had when
// user was loaded. What a logged-in Player changes goes through it, so that a request
// still in flight when those methods were removed changes nothing. See ADR 0001.
func AsLoaded(user *User) *model.Builder[User] {
	return model.Query[User]().
		WhereEq("id", user.ID).
		WhereEq("password", user.Password).
		WhereEq("provider", user.Provider).
		WhereEq("provider_id", user.ProviderID)
}

// Users is the app's [auth.Users]: a new password is stored only for an Account that
// is still as loaded.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) UpdatePassword(ctx context.Context, user *User, hash string) error {
	updated, err := AsLoaded(user).Update(ctx, db.Values{"password": hash})
	if err != nil {
		return fmt.Errorf("updating a password: %w", err)
	}
	if updated == 0 {
		return auth.ErrUnauthenticated
	}

	return nil
}
