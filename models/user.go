package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/mail"
)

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
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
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
