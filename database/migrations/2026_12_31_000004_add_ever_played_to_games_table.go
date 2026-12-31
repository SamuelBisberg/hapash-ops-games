package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A search can't order empty values last, and PostgreSQL puts them first in a descending
// order, so Recently played orders by this column before last_played_at.
func addEverPlayedToGamesTable(ctx context.Context) error {
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Boolean("ever_played").StoredAs("last_played_at IS NOT NULL")
	})
}
