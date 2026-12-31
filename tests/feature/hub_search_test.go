package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/laraveltest"
)

// found is the IDs of the Games the Hub lists when a Player has typed the search.
func found(t *testing.T, client *laraveltest.Client, search string) []string {
	t.Helper()

	games := client.Get("/?q=" + url.QueryEscape(search)).AssertInertia("Hub").Prop[[]map[string]any]("games")
	ids := []string{}
	for _, game := range games {
		id, _ := game["id"].(string)
		ids = append(ids, id)
	}

	return ids
}

func assertFound(t *testing.T, client *laraveltest.Client, search string, want ...string) {
	t.Helper()

	if got := found(t, client, search); !slices.Equal(got, want) {
		t.Errorf("searching %q: want %q, got %q", search, want, got)
	}
}

func TestSearchingFindsAGameByPartOfItsNameWhateverTheCase(t *testing.T) {
	assertFound(t, seededGames(t), "TAC-t", "tic-tac-toe")
}

func TestSearchingFindsAGameByItsDescription(t *testing.T) {
	assertFound(t, seededGames(t), "checkmate", "chess")
}

func TestSearchResultsListPlayableGamesFirst(t *testing.T) {
	assertFound(t, seededGames(t), "a",
		"memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess")
}

func TestASearchThatMatchesNothingListsNoGames(t *testing.T) {
	assertFound(t, seededGames(t), "backgammon")
}

func TestABlankSearchListsEveryGame(t *testing.T) {
	assertFound(t, seededGames(t), "   ",
		"memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess")
}

func TestWildcardsInASearchAreTakenLiterally(t *testing.T) {
	assertFound(t, seededGames(t), "%")
}

func TestSearchingLeavesOutAGameThatRequiresSocketsWhileTheyAreOff(t *testing.T) {
	assertFound(t, withASocketGame(t, seededGames(t)), "made up")
}

func TestSearchingFindsAGameThatRequiresSocketsWhileTheyAreOn(t *testing.T) {
	assertFound(t, withASocketGame(t, seededGames(t, socketsSwitchedOn())), "made up", "made-up")
}

func TestTheHubHandsBackTheSearchItListedBy(t *testing.T) {
	seededGames(t).Get("/?q=%20chess%20").AssertOK().AssertProp("query", map[string]any{"q": "chess", "type": "", "players_from": 0, "players_to": 0, "length": 0, "favorites": false, "sort": ""})
}
