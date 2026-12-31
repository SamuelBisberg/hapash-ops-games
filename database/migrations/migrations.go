package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_30_000001_create_rooms_table", Run: createRoomsTable},
	{Name: "2026_12_30_000002_create_room_players_table", Run: createRoomPlayersTable},
	{Name: "2026_12_30_000010_create_matches_table", Run: createMatchesTable},
	{Name: "2026_12_30_000011_create_match_players_table", Run: createMatchPlayersTable},
	{Name: "2026_12_31_000001_create_avatars_table", Run: createAvatarsTable},
	{Name: "2026_12_31_000002_create_games_table", Run: createGamesTable},
	{Name: "2026_12_31_000003_create_favorites_table", Run: createFavoritesTable},
	{Name: "2026_12_31_000004_add_ever_played_to_games_table", Run: addEverPlayedToGamesTable},
}
