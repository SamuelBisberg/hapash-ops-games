package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_30_000000_add_unique_nickname_index_to_users_table", Run: addUniqueNicknameIndexToUsersTable},
	{Name: "2026_12_30_000001_add_social_sign_in_to_users_table", Run: addSocialSignInToUsersTable},
}
