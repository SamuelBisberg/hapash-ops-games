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
		table.String("status")
		table.Boolean("ready").Default(false)
		// The Host's choice of who plays the next Match, where they made one...
		table.Boolean("picked").Nullable()
		// When they last came in, which orders who has been in the Room longest...
		table.Timestamp("joined_at")
		// When their browser last checked in...
		table.Timestamp("last_seen_at")
		table.Timestamps()

		table.Unique("room_id", "user_id")
		table.Unique("room_id", "guest_key")
	})
}
