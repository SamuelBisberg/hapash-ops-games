package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMatchesTable(ctx context.Context) error {
	return schema.Create(ctx, "matches", func(table *schema.Blueprint) {
		table.ID()
		// Empty for a Single-player Match...
		table.ForeignID("room_id").Nullable().Constrained().NullOnDelete()
		table.String("game_id")
		table.JSONB("state")
		table.String("status")
		// Whether its Room was hidden when it ended, which keeps the result to the Room...
		table.Boolean("hidden").Default(false)
		// All empty for a Single-player Match, which has no time limit...
		table.Integer("time_limit").Nullable()
		table.String("penalty").Nullable()
		// When the Turn or Round being played runs out of time...
		table.Timestamp("deadline").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Index("room_id")
		table.Index("ended_at")
	})
}
