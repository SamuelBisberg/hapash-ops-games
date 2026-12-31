package actions

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/games"
)

// AsNamed is catalog with each Game's name and length as the games table has them, which
// is what Players are shown. A Game with no row keeps the catalog's.
func AsNamed(ctx context.Context, catalog games.Catalog) (games.Catalog, error) {
	ids := make([]any, len(catalog))
	for i, game := range catalog {
		ids[i] = game.ID
	}
	rows, err := model.Query[models.Game]().WhereIn("game_id", ids).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("naming the Games: %w", err)
	}

	named := slices.Clone(catalog)
	for _, row := range rows {
		i := slices.IndexFunc(named, func(game games.Game) bool { return game.ID == row.GameID })
		named[i].Name, named[i].Minutes = row.Name, row.Minutes
	}

	return named, nil
}

// NamedGame is the catalog's Game with id, named as [AsNamed] has it.
func NamedGame(ctx context.Context, id games.ID) (games.Game, error) {
	game, ok := services.From(ctx).Games.Find(id)
	if !ok {
		return games.Game{}, nil
	}
	named, err := AsNamed(ctx, games.Catalog{game})
	if err != nil {
		return games.Game{}, err
	}

	return named[0], nil
}
