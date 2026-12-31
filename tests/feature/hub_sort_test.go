package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// playTicTacToe starts a Tic-Tac-Toe Match in a new Room of two Guests.
func playTicTacToe(t *testing.T, dana *laraveltest.Client) {
	t.Helper()

	code := createRoom(t, dana, "Dana")
	noa := dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	newMatch(t, dana, noa, code)
}

func TestTheHubListsTheMostPlayedGamesFirst(t *testing.T) {
	client := seededGames(t)

	playTicTacToe(t, client)

	assertListed(t, client, "",
		"tic-tac-toe", "memory-match", "lowest-unique-number", "code-breaker", "chess")
}

func playMemoryMatch(client *laraveltest.Client) {
	client.Post("/memory-match", nil).AssertRedirectToRoute("memory-match")
}

func TestASinglePlayerMatchCountsTowardsPopular(t *testing.T) {
	client := seededGames(t)

	playTicTacToe(t, client.NewBrowser())
	playMemoryMatch(client)
	playMemoryMatch(client)

	assertListed(t, client, "",
		"memory-match", "tic-tac-toe", "lowest-unique-number", "code-breaker", "chess")
}

func TestRecentlyPlayedListsTheLatestMatchFirstAndNeverPlayedGamesLast(t *testing.T) {
	client := seededGames(t)

	playMemoryMatch(client)
	playMemoryMatch(client)
	client.Travel(time.Minute)
	playTicTacToe(t, client.NewBrowser())

	assertListed(t, client, "sort=recent",
		"tic-tac-toe", "memory-match", "lowest-unique-number", "code-breaker", "chess")
}

// changeGame sets columns of a Game's row, as time or a later release would.
func changeGame(t *testing.T, client *laraveltest.Client, id string, values db.Values) {
	t.Helper()

	if _, err := db.Table("games").Where("game_id", "=", id).Update(client.Context(), values); err != nil {
		t.Fatal(err)
	}
}

func TestNewestListsTheGamesAddedLastFirst(t *testing.T) {
	client := seededGames(t)
	added := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for days, id := range []string{"tic-tac-toe", "memory-match", "lowest-unique-number", "chess", "code-breaker"} {
		changeGame(t, client, id, db.Values{"created_at": added.AddDate(0, 0, days)})
	}

	assertListed(t, client, "sort=newest",
		"lowest-unique-number", "memory-match", "tic-tac-toe", "code-breaker", "chess")
}

func TestEverySortListsPlayableGamesFirst(t *testing.T) {
	client := seededGames(t)
	// A Game that is no longer playable keeps what it was played and when.
	changeGame(t, client, "chess", db.Values{
		"times_played":   100,
		"last_played_at": time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		"created_at":     time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
	})

	for _, sort := range []string{"", "newest", "recent"} {
		games := hubGames(client, "/?sort="+sort)
		if first := games[0]["id"]; first == "chess" {
			t.Errorf("sort %q: want a playable Game first, got %v", sort, first)
		}
	}
}

func TestTheSortIsHandedBackAndUnknownOnesFallBackToPopular(t *testing.T) {
	client := seededGames(t)

	for asked, want := range map[string]string{
		"newest": "newest", "recent": "recent", "popular": "", "alphabetical": "",
	} {
		client.Get("/?sort="+asked).AssertProp("query", map[string]any{
			"q": "", "type": "", "players_from": 0, "players_to": 0, "length": 0, "favorites": false, "sort": want,
		})
	}
}

func TestAGameSaysHowManyMatchesHaveBeenPlayed(t *testing.T) {
	client := seededGames(t)
	changeGame(t, client, "tic-tac-toe", db.Values{"times_played": 7})

	for _, game := range hubGames(client, "/") {
		if game["id"] == "tic-tac-toe" {
			if game["times_played"] != float64(7) {
				t.Errorf("want 7 Matches played, got %v", game["times_played"])
			}

			return
		}
	}
	t.Error("Tic-Tac-Toe isn't listed")
}
