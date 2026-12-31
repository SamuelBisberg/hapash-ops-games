package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests"
)

// renameGame gives the Game a row with a name and length that the code catalog hasn't.
func renameGame(t *testing.T, client *laraveltest.Client, id, name string, minutes int) {
	t.Helper()

	err := db.Table("games").Insert(client.Context(), db.Values{
		"game_id": id, "name": name, "section": "multiplayer", "minutes": minutes,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestLiveNowNamesAGameAsTheTableDoes(t *testing.T) {
	dana, _, gil, _ := liveRoom(t)
	renameGame(t, dana, "tic-tac-toe", "Noughts and Crosses", 4)

	if got := onlyLive(t, gil).Game; got != "Noughts and Crosses" {
		t.Errorf("want the table's name, got %q", got)
	}
}

func TestAResultIsAnnouncedWithTheNameInTheTable(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	renameGame(t, dana, "tic-tac-toe", "Noughts and Crosses", 4)
	winner := startsFirst(t, dana, code)

	playOut(t, dana, noa, code)

	assertAnnounced(t, gil, winner+" won Noughts and Crosses")
}

func TestARoomShowsAGamesNameAndLengthFromTheTable(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	renameGame(t, dana, "tic-tac-toe", "Noughts and Crosses", 4)
	renameGame(t, dana, "lowest-unique-number", "Odd One Out", 6)

	dana.Get("/rooms/"+code).
		AssertProp("room.game.name", "Noughts and Crosses").
		AssertProp("room.game.minutes", 4)
	var offered []string
	for _, game := range dana.Get("/rooms/" + code).Prop[[]struct {
		Name string `json:"name"`
	}]("room.games") {
		offered = append(offered, game.Name)
	}
	if want := []string{"Noughts and Crosses", "Odd One Out"}; !slices.Equal(offered, want) {
		t.Errorf("want the Host offered %q, got %q", want, offered)
	}

	// A Match keeps its own Game's name after the Room has moved to another.
	newMatch(t, dana, noa, code)
	playOut(t, dana, noa, code)
	switchGame(dana, code, "lowest-unique-number").AssertValid()

	noa.Get("/rooms/"+code).AssertProp("room.match.game_name", "Noughts and Crosses")
}

func TestARefusalToStartOrPickNamesTheGameAsTheTableDoes(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	renameGame(t, dana, "tic-tac-toe", "Noughts and Crosses", 4)
	renameGame(t, dana, "lowest-unique-number", "Odd One Out", 6)

	sendPick(dana, code, url.Values{"players[]": {"1", "2", "3"}}).AssertInvalidMessage("pick", "Noughts and Crosses takes 2 Players.")

	switchGame(dana, code, "lowest-unique-number").AssertValid()
	setReady(noa, code).AssertValid()

	// The rules still ask for the number of Players the code does.
	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", "Odd One Out needs 3 Players.")
	assertStartRefused(dana, code, "Odd One Out needs 3 Players.")
}

func TestThoseOutsideARoomAreToldItsGameByTheTablesName(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	renameGame(t, dana, "tic-tac-toe", "Noughts and Crosses", 4)

	gil.Get("/rooms/"+code).AssertInertia("rooms/Join").AssertProp("game.name", "Noughts and Crosses")

	room := onlyLive(t, gil).Room
	ask := fmt.Sprintf("/live/%d/join-request", room)
	gil.Post(ask, url.Values{"nickname": {"Gil"}}).AssertValid()

	gil.Get(ask).AssertInertia("rooms/Waiting").AssertProp("game.name", "Noughts and Crosses")
}

func TestTheMemoryMatchPageTakesItsNameFromTheTable(t *testing.T) {
	client := tests.New(t)
	renameGame(t, client, "memory-match", "Pairs", 5)

	client.Get("/memory-match").
		AssertProp("game.name", "Pairs").
		AssertSee("Pairs · HapashOps</title>")
}
