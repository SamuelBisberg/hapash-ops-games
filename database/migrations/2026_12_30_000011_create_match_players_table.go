package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMatchPlayersTable(ctx context.Context) error {
	return schema.Create(ctx, "match_players", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("match_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("guest_key").Nullable()
		table.String("nickname").Nullable()
		table.Integer("seat")
		table.Integer("score").Nullable()
		table.String("outcome").Nullable()
		table.Timestamps()

		table.Unique("match_id", "seat")
		table.Index("user_id")
		table.Index("guest_key")
	})
}
