package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createRoomsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "rooms", func(table *schema.Blueprint) {
		table.ID()
		table.String("code")
		table.String("game_id")
		// No foreign key: room_players needs rooms first...
		table.BigInteger("host_id").Nullable()
		table.Integer("time_limit")
		table.String("penalty")
		table.Timestamp("last_activity_at")
		table.Timestamp("closed_at").Nullable()
		table.Boolean("hidden").Default(false)
		table.Boolean("picks_open").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	// A closed Room's code is free to be used again...
	_, err := db.Exec(ctx, "create unique index rooms_open_code_unique on rooms (code) where closed_at is null")

	return err
}
