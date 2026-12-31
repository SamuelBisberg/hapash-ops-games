package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFavoritesTable(ctx context.Context) error {
	return schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		// The Game's permanent ID, as in matches.
		table.String("game_id")
		table.Foreign("game_id").References("games", "game_id").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("user_id", "game_id")
	})
}
