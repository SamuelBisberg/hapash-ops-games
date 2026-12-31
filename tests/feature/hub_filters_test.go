package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
)

// assertListed checks the IDs of the Games the Hub lists for the query string.
func assertListed(t *testing.T, client *laraveltest.Client, query string, want ...string) {
	t.Helper()

	games := client.Get("/?" + query).AssertInertia("Hub").Prop[[]map[string]any]("games")
	ids := []string{}
	for _, game := range games {
		id, _ := game["id"].(string)
		ids = append(ids, id)
	}
	if !slices.Equal(ids, want) {
		t.Errorf("/?%s: want %q, got %q", query, want, ids)
	}
}

func TestFilteringByTypeListsOnlyThatKindOfGame(t *testing.T) {
	client := seededGames(t)

	assertListed(t, client, "type=single-player", "memory-match", "code-breaker")
	assertListed(t, client, "type=multiplayer", "tic-tac-toe", "lowest-unique-number", "chess")
}

func TestFilteringByPlayersListsTheGamesThatTakeANumberInTheRange(t *testing.T) {
	client := seededGames(t)

	assertListed(t, client, "players_from=1&players_to=1", "memory-match", "code-breaker")
	assertListed(t, client, "players_from=2&players_to=2", "tic-tac-toe", "chess")
	assertListed(t, client, "players_from=3&players_to=3", "lowest-unique-number")
	assertListed(t, client, "players_from=15", "lowest-unique-number")
	assertListed(t, client, "players_from=2&players_to=3", "tic-tac-toe", "lowest-unique-number", "chess")
	assertListed(t, client, "players_from=3&players_to=2", "tic-tac-toe", "lowest-unique-number", "chess")
}

func TestFilteringByLengthLeavesOutGamesOfUnknownLength(t *testing.T) {
	client := seededGames(t)

	assertListed(t, client, "length=2", "memory-match", "tic-tac-toe")
	assertListed(t, client, "length=5", "memory-match", "tic-tac-toe", "lowest-unique-number")
}

func TestFiltersCombineWithEachOtherAndWithTheSearch(t *testing.T) {
	client := seededGames(t)

	assertListed(t, client, "type=multiplayer&players_from=2&players_to=2&length=5", "tic-tac-toe")
	assertListed(t, client, "type=multiplayer&q=che", "chess")
	assertListed(t, client, "length=2&q=che")
}

func TestUnknownFilterValuesFallBackToTheDefaults(t *testing.T) {
	client := seededGames(t)
	everything := []string{"memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess"}

	for _, unknown := range []string{
		"type=puzzle&players_from=16&players_to=15&length=3",
		"players_from=-1&players_to=-1&length=-2",
		"players_from=two&players_to=three&length=short",
	} {
		assertListed(t, client, unknown, everything...)
		client.Get("/?"+unknown).AssertProp("query", map[string]any{
			"q": "", "type": "", "players_from": 0, "players_to": 0, "length": 0, "favorites": false, "sort": "",
		})
	}
}

func TestTheHubHandsBackTheFiltersItListedBy(t *testing.T) {
	seededGames(t).Get("/?type=multiplayer&players_from=3&players_to=8&length=5").AssertOK().AssertProp("query", map[string]any{
		"q": "", "type": "multiplayer", "players_from": 3, "players_to": 8, "length": 5, "favorites": false, "sort": "",
	})
}

func TestFilteringByFavoritesListsOnlyThemInTheUsualOrder(t *testing.T) {
	client := favoritingPlayer(t)
	client.Post("/favorites/chess", nil)
	client.Post("/favorites/memory-match", nil)

	assertListed(t, client, "favorites=true", "memory-match", "chess")
}

func TestAPlayerWithNoFavoritesFiltersToNothing(t *testing.T) {
	assertListed(t, favoritingPlayer(t), "favorites=true")
}

func TestFavoritesCombineWithTheOtherFilters(t *testing.T) {
	client := favoritingPlayer(t)
	client.Post("/favorites/chess", nil)
	client.Post("/favorites/memory-match", nil)

	assertListed(t, client, "favorites=true&type=multiplayer", "chess")
	client.Get("/?favorites=true&type=multiplayer").AssertProp("query", map[string]any{
		"q": "", "type": "multiplayer", "players_from": 0, "players_to": 0, "length": 0, "favorites": true, "sort": "",
	})
}

func TestAGuestAskingForFavoritesIsListedEveryGame(t *testing.T) {
	client := seededGames(t)

	assertListed(t, client, "favorites=true", "memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess")
	client.Get("/?favorites=true").AssertProp("query", map[string]any{
		"q": "", "type": "", "players_from": 0, "players_to": 0, "length": 0, "favorites": false, "sort": "",
	})
}
