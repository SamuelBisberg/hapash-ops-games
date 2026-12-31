package seeders

import (
	"context"
	"database/sql"
	"errors"

	"github.com/spatie/laravel-medialibrary-go"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	catalog "app/support/games"
)

// games can run again, as on each release: it adds the Games that are new in code, and
// overwrites only what code owns. Names, descriptions, lengths and pictures are the
// table's once seeded, except a length it doesn't have yet, and rows that aren't in code
// are left alone.
func games(ctx context.Context) error {
	for _, game := range catalog.All {
		existing, err := model.Query[models.Game]().WhereEq("game_id", game.ID).First(ctx)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			existing = models.Game{
				GameID:          game.ID,
				Name:            game.Name,
				Description:     game.Description,
				Section:         game.Section,
				MinPlayers:      game.MinPlayers,
				MaxPlayers:      game.MaxPlayers,
				Minutes:         game.Minutes,
				RequiresSockets: game.RequiresSockets,
				Playable:        game.Playable,
			}
			err = model.Create(ctx, &existing)
		case err == nil:
			owned := db.Values{
				"section":          game.Section,
				"min_players":      game.MinPlayers,
				"max_players":      game.MaxPlayers,
				"requires_sockets": game.RequiresSockets,
				"playable":         game.Playable,
			}
			// A length of 0 is one that wasn't known yet, so there is no edit to keep.
			if existing.Minutes == 0 {
				owned["minutes"] = game.Minutes
			}
			err = model.Update(ctx, &existing, owned)
		}
		if err != nil {
			return err
		}
		if err := addGamePicture(ctx, &existing); err != nil {
			return err
		}
	}

	return nil
}

// addGamePicture leaves a Game that has its picture alone.
func addGamePicture(ctx context.Context, game *models.Game) error {
	owner, err := medialibrary.OwnerOf(game)
	if err != nil {
		return err
	}
	has, err := medialibrary.From(ctx).HasMedia(ctx, owner, models.GamePicture)
	if err != nil || has {
		return err
	}

	file, err := catalog.Picture(game.GameID)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = medialibrary.AddMediaFromStream(ctx, game, string(game.GameID)+".svg", file).
		ToMediaCollection(ctx, models.GamePicture)

	return err
}
