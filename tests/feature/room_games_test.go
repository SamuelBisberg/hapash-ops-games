package feature_test

import (
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

// switchGame sends what the Lobby's Game control does.
func switchGame(player *laraveltest.Client, code, game string) *webtest.Response {
	return player.From("/rooms/"+code).Put("/rooms/"+code+"/game", url.Values{"game": {game}})
}

func assertGame(player *laraveltest.Client, code, game string) {
	player.Get("/rooms/"+code).AssertProp("room.game.id", game)
}

func TestTheHostSwitchesTheRoomToAnotherGameAndBack(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)

	switchGame(dana, code, "lowest-unique-number").
		AssertRedirect("/rooms/" + code).
		AssertValid()

	assertGame(noa, code, "lowest-unique-number")
	// Two are too few for it.
	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", "Lowest Unique Number needs 3 Players.")
	setReady(noa, code).AssertValid()
	assertStartRefused(dana, code, "Lowest Unique Number needs 3 Players.")

	switchGame(dana, code, "tic-tac-toe").AssertValid()

	assertGame(noa, code, "tic-tac-toe")
	newMatch(t, dana, noa, code)
	if match := matchIn(noa, code); match == nil || match.Finished {
		t.Errorf("want a Tic-Tac-Toe Match in play, got %+v", match)
	}
}

func TestSwitchingGameResetsReadyAndTakesTheNewGamesDefaults(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	changeSettings(dana, code, 15, "lose").AssertValid()
	setReady(noa, code).AssertValid()

	switchGame(dana, code, "lowest-unique-number").AssertValid()

	assertSettings(noa, code, 30, "none")
	assertReady(t, dana, code)

	changeSettings(dana, code, 60, "none").AssertValid()
	setReady(noa, code).AssertValid()

	switchGame(dana, code, "tic-tac-toe").AssertValid()

	assertSettings(noa, code, 30, "lose")
	assertReady(t, dana, code)
}

func TestChoosingTheGameTheRoomHasChangesNothing(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	changeSettings(dana, code, 15, "none").AssertValid()
	setReady(noa, code).AssertValid()

	switchGame(dana, code, "tic-tac-toe").AssertValid()

	assertSettings(dana, code, 15, "none")
	assertReady(t, dana, code, "Noa")
}

func TestOnlyTheHostSwitchesTheGame(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)

	switchGame(noa, code, "lowest-unique-number").
		AssertInvalidMessage("game", "Only the Host can switch the Game.")
	switchGame(dana.NewBrowser(), code, "lowest-unique-number").
		AssertInvalidMessage("game", "You aren't in this Room.")

	assertGame(dana, code, "tic-tac-toe")
}

func TestTheGameStaysPutWhileAMatchIsPlayed(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	newMatch(t, dana, noa, code)

	switchGame(dana, code, "lowest-unique-number").AssertInvalidMessage("game", "A Match is being played.")

	assertGame(dana, code, "tic-tac-toe")
}

func TestARoomOnlySwitchesToAPlayableGameThatIsOffered(t *testing.T) {
	dana, _, code := ticTacToeRoom(t)
	withASocketGame(t, dana)

	// Coming soon, Single-player, unknown, and one that requires sockets while they're off.
	for _, game := range []string{"chess", "memory-match", "ludo", "made-up"} {
		switchGame(dana, code, game).AssertInvalidMessage("game", "This Game can't be played in a Room.")
	}
	dana.From("/rooms/"+code).Put("/rooms/"+code+"/game", url.Values{}).AssertInvalid("game")

	assertGame(dana, code, "tic-tac-toe")
}

func TestARoomSwitchesToAGameThatRequiresSocketsWhileTheyAreOn(t *testing.T) {
	dana := withASocketGame(t, tests.New(t, socketsSwitchedOn()))
	// No socket server runs for the updates to go to.
	broadcasttest.New(dana)
	code := createRoom(t, dana, "Dana")

	switchGame(dana, code, "made-up").AssertValid()

	assertGame(dana, code, "made-up")
}

// offeredGames is the IDs of the Games the Player can switch the Room to.
func offeredGames(player *laraveltest.Client, code string) []string {
	var offered []string
	for _, game := range player.Get("/rooms/" + code).Prop[[]struct {
		ID string `json:"id"`
	}]("room.games") {
		offered = append(offered, game.ID)
	}

	return offered
}

func TestTheHostIsOfferedTheGamesToSwitchToBetweenMatches(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	withASocketGame(t, dana)
	want := []string{"tic-tac-toe", "lowest-unique-number"}

	if got := offeredGames(dana, code); !slices.Equal(got, want) {
		t.Errorf("want the Host offered %q, got %q", want, got)
	}
	if got := offeredGames(noa, code); got != nil {
		t.Errorf("want nothing offered to the others, got %q", got)
	}

	newMatch(t, dana, noa, code)
	if got := offeredGames(dana, code); got != nil {
		t.Errorf("want nothing offered during a Match, got %q", got)
	}
}
