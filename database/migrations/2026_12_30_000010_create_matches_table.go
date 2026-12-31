package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMatchesTable(ctx context.Context) error {
	return schema.Create(ctx, "matches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("room_id").Nullable().Constrained().NullOnDelete()
		table.String("game_id")
		table.JSONB("state")
		table.String("status")
		table.Boolean("hidden").Default(false)
		table.Integer("time_limit").Nullable()
		table.String("penalty").Nullable()
		table.Timestamp("deadline").Nullable()
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()

		table.Index("room_id")
		table.Index("ended_at")
	})
}
