package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addUniqueNicknameIndexToUsersTable(ctx context.Context) error {
	// The schema builder indexes columns, not expressions...
	_, err := db.Exec(ctx, "create unique index users_name_lower_unique on users (lower(name))")

	return err
}
