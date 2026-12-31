package feature_test

import (
	"reflect"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

// seededGames is a browser of an application that has its Games.
func seededGames(t *testing.T, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return tests.New(t, append(with, laraveltest.FakeDisk("public"))...).Seed("games")
}

func listed(id, name, section string, min, max, minutes int, playable bool) map[string]any {
	return map[string]any{
		"id":               id,
		"name":             name,
		"section":          section,
		"min_players":      float64(min),
		"max_players":      float64(max),
		"minutes":          float64(minutes),
		"requires_sockets": false,
		"playable":         playable,
		"times_played":     float64(0),
	}
}

var theFiveGames = []map[string]any{
	listed("memory-match", "Memory Match", "single-player", 1, 1, 2, true),
	listed("code-breaker", "Code Breaker", "single-player", 1, 1, 5, true),
	listed("tic-tac-toe", "Tic-Tac-Toe", "multiplayer", 2, 2, 1, true),
	listed("lowest-unique-number", "Lowest Unique Number", "multiplayer", 3, 15, 3, true),
	listed("chess", "Chess", "multiplayer", 2, 2, 0, false),
}

// hubGames is the page of Games the Hub lists at the path.
func hubGames(client *laraveltest.Client, path string) []map[string]any {
	return client.Get(path).AssertInertia("Hub").Prop[[]map[string]any]("games.data")
}

// assertGames checks the Hub's list, apart from what is written and drawn for a card,
// which every seeded Game has to have.
func assertGames(t *testing.T, client *laraveltest.Client, want []map[string]any) {
	t.Helper()

	games := hubGames(client, "/")
	for _, game := range games {
		id, _ := game["id"].(string)
		if description, _ := game["description"].(string); description == "" {
			t.Errorf("want a description for %s", id)
		}
		if url, _ := game["picture_url"].(string); !strings.HasSuffix(url, "/"+id+".svg") {
			t.Errorf("want the URL of the picture of %s, got %v", id, game["picture_url"])
		}
		delete(game, "description")
		delete(game, "picture_url")
	}
	if !reflect.DeepEqual(games, want) {
		t.Errorf("want the Games\n%v\ngot\n%v", want, games)
	}
}

func TestGuestsSeeTheFiveGamesOnTheHubPlayableOnesFirst(t *testing.T) {
	assertGames(t, seededGames(t), theFiveGames)
}

func TestLoggedInPlayersSeeTheFiveGamesOnTheHub(t *testing.T) {
	client := seededGames(t)
	user := client.Create(factories.User)

	assertGames(t, client.ActingAs(&user), theFiveGames)
}

// announce adds a Coming soon Game by hand, with no code and no picture.
func announce(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	err := db.Table("games").Insert(client.Context(), db.Values{
		"game_id": "made-up-soon", "name": "Made Up Soon", "section": "multiplayer",
	})
	if err != nil {
		t.Fatal(err)
	}

	return client
}

var theAnnouncedGame = map[string]any{
	"id":               "made-up-soon",
	"name":             "Made Up Soon",
	"description":      "",
	"section":          "multiplayer",
	"min_players":      float64(1),
	"max_players":      float64(1),
	"minutes":          float64(0),
	"requires_sockets": false,
	"playable":         false,
	"picture_url":      nil,
	"times_played":     float64(0),
}

func TestAGameAddedOnlyToTheTableIsListedWithoutAPicture(t *testing.T) {
	client := announce(t, tests.New(t))

	client.Get("/").AssertOK().AssertProp("games.data", []map[string]any{theAnnouncedGame})
}

func TestSeedingAgainKeepsWhatTheTableOwnsAndRestoresWhatCodeOwns(t *testing.T) {
	client := announce(t, seededGames(t))
	edit := func(id string, values db.Values) {
		t.Helper()
		if _, err := db.Table("games").Where("game_id", "=", id).Update(client.Context(), values); err != nil {
			t.Fatal(err)
		}
	}
	edit("chess", db.Values{
		"name": "Office Chess", "description": "Ours now.", "minutes": 9,
		"section": "single-player", "min_players": 7, "max_players": 8,
		"requires_sockets": true, "playable": true,
	})
	edit("made-up-soon", db.Values{"max_players": 6})

	client.Seed("games")

	client.AssertDatabaseHas("games", db.Values{
		"game_id": "chess", "name": "Office Chess", "description": "Ours now.", "minutes": 9,
		"section": "multiplayer", "min_players": 2, "max_players": 2,
		"requires_sockets": false, "playable": false,
	})
	client.AssertDatabaseHas("games", db.Values{"game_id": "made-up-soon", "name": "Made Up Soon", "max_players": 6})
	client.AssertDatabaseCount("games", 6)
	client.AssertDatabaseCount("media", 5)
}

func TestSeedingGivesALengthToAGameThatHadNone(t *testing.T) {
	client := seededGames(t)
	// As Code Breaker was seeded while it was only announced.
	changeGame(t, client, "code-breaker", db.Values{"minutes": 0, "playable": false})

	client.Seed("games")

	client.AssertDatabaseHas("games", db.Values{"game_id": "code-breaker", "minutes": 5, "playable": true})
}
