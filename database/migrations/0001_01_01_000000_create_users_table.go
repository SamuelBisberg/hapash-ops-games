package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	if err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password").Nullable()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		table.String("avatar").Nullable()
		table.RememberToken()
		table.Timestamps()

		table.Unique("provider", "provider_id")
	}); err != nil {
		return err
	}

	// The schema builder indexes columns, not expressions...
	_, err := db.Exec(ctx, "create unique index users_name_lower_unique on users (lower(name))")

	return err
}
