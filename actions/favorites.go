package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/games"
)

// Favorites lists the permanent IDs of the Account's Favorites, the first added first.
// A Guest, who is nil, has none.
func Favorites(ctx context.Context, user *models.User) ([]games.ID, error) {
	if user == nil {
		return []games.ID{}, nil
	}

	ids, err := db.Table("favorites").Where("user_id", "=", user.ID).OrderBy("id").Pluck[games.ID](ctx, "game_id")
	if err != nil {
		return nil, fmt.Errorf("listing the Favorites: %w", err)
	}

	return append([]games.ID{}, ids...), nil
}

// AddFavorite makes the Game a Favorite of the Account, if it isn't one already. It
// reports false when there is no such Game.
func AddFavorite(ctx context.Context, user *models.User, game games.ID) (bool, error) {
	exists, err := model.Query[models.Game]().WhereEq("game_id", game).Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("finding the Game to favorite: %w", err)
	}
	if !exists {
		return false, nil
	}

	_, err = db.Table("favorites").InsertOrIgnore(ctx, db.Values{"user_id": user.ID, "game_id": game})
	if err != nil {
		return false, fmt.Errorf("adding a Favorite: %w", err)
	}

	return true, nil
}

// RemoveFavorite takes the Game out of the Account's Favorites, if it is one.
func RemoveFavorite(ctx context.Context, user *models.User, game games.ID) error {
	_, err := db.Table("favorites").Where("user_id", "=", user.ID).Where("game_id", "=", game).Delete(ctx)
	if err != nil {
		return fmt.Errorf("removing a Favorite: %w", err)
	}

	return nil
}
