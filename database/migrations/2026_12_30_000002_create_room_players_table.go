package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRoomPlayersTable(ctx context.Context) error {
	return schema.Create(ctx, "room_players", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("room_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("guest_key").Nullable()
		table.String("nickname")
		table.String("avatar").Nullable()
		table.String("status")
		table.Boolean("ready").Default(false)
		table.Boolean("picked").Default(false)
		table.Timestamp("joined_at")
		table.Timestamp("last_seen_at")
		table.Timestamps()

		table.Unique("room_id", "user_id")
		table.Unique("room_id", "guest_key")
	})
}
