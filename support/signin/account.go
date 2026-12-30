package signin

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// AsLoaded queries user only while the Account has the sign-in methods it had when
// user was loaded. What a logged-in Player changes goes through it, so that a request
// still in flight when those methods were removed changes nothing. See ADR 0001.
func AsLoaded(user *models.User) *model.Builder[models.User] {
	return model.Query[models.User]().
		WhereEq("id", user.ID).
		WhereEq("password", user.Password).
		WhereEq("provider", user.Provider).
		WhereEq("provider_id", user.ProviderID)
}

// Users is the app's [auth.Users]: a new password is stored only for an Account that
// is still as loaded.
type Users struct {
	auth.ModelUsers[models.User]
}

func (Users) UpdatePassword(ctx context.Context, user *models.User, hash string) error {
	updated, err := AsLoaded(user).Update(ctx, db.Values{"password": hash})
	if err == nil && updated == 0 {
		return auth.ErrUnauthenticated
	}

	return err
}
