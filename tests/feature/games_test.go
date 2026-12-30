package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func listed(id, name, section string, min, max, minutes int, playable bool) map[string]any {
	return map[string]any{
		"id":          id,
		"name":        name,
		"section":     section,
		"min_players": min,
		"max_players": max,
		"minutes":     minutes,
		"playable":    playable,
	}
}

var theFiveGames = []map[string]any{
	listed("memory-match", "Memory Match", "single-player", 1, 1, 2, true),
	listed("code-breaker", "Code Breaker", "single-player", 1, 1, 0, false),
	listed("tic-tac-toe", "Tic-Tac-Toe", "multiplayer", 2, 2, 1, true),
	listed("lowest-unique-number", "Lowest Unique Number", "multiplayer", 3, 15, 3, true),
	listed("chess", "Chess", "multiplayer", 2, 2, 0, false),
}

func TestGuestsSeeTheFiveGamesOnTheHub(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertInertia("Hub").AssertProp("games", theFiveGames)
}

func TestLoggedInPlayersSeeTheFiveGamesOnTheHub(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertInertia("Hub").AssertProp("games", theFiveGames)
}
