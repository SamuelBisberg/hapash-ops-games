package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAvatarsTable(ctx context.Context) error {
	return schema.Create(ctx, "avatars", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("collection")
		table.String("name")
		table.Timestamps()
	})
}
