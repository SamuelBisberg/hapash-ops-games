package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMatchesTable(ctx context.Context) error {
	return schema.Create(ctx, "matches", func(table *schema.Blueprint) {
		table.ID()
		table.String("game_id")
		table.JSONB("state")
		table.String("status")
		table.Timestamp("started_at")
		table.Timestamp("ended_at").Nullable()
		table.Timestamps()
	})
}
