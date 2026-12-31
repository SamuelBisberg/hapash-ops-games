package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTable(ctx context.Context) error {
	return schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("game_id").Unique()
		table.String("name")
		table.Text("description").Default("")
		table.String("section")
		table.Integer("min_players").Default(1)
		table.Integer("max_players").Default(1)
		table.Integer("minutes").Default(0)
		table.Boolean("requires_sockets").Default(false)
		table.Boolean("playable").Default(false)
		table.Integer("times_played").Default(0)
		table.Timestamp("last_played_at").Nullable()
		// A search can't order empty values last, and PostgreSQL puts them first in a
		// descending order, so Recently played orders by this column before last_played_at.
		table.Boolean("ever_played").StoredAs("last_played_at IS NOT NULL")
		// Not Timestamps, so that a row added by hand has its times too.
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
	})
}
