package feature_test

import (
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/support/games"
	"app/tests"
)

// ticTacToeRoom is a Room that Dana, its Host, and Noa are in.
func ticTacToeRoom(t *testing.T) (dana, noa *laraveltest.Client, code string) {
	t.Helper()

	dana = tests.New(t)
	code = createRoom(t, dana, "Dana")
	noa = dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()

	return dana, noa, code
}

func setReady(player *laraveltest.Client, code string) *webtest.Response {
	return player.From("/rooms/"+code).Post("/rooms/"+code+"/ready", nil)
}

func unsetReady(player *laraveltest.Client, code string) *webtest.Response {
	return player.From("/rooms/" + code).Delete("/rooms/" + code + "/ready")
}

// readyPlayers is the Nicknames the Lobby shows as ready.
func readyPlayers(player *laraveltest.Client, code string) []string {
	var ready []string
	for _, listed := range player.Get("/rooms/" + code).Prop[[]struct {
		Nickname string `json:"nickname"`
		Ready    bool   `json:"ready"`
	}]("room.players") {
		if listed.Ready {
			ready = append(ready, listed.Nickname)
		}
	}

	return ready
}

func assertReady(t *testing.T, player *laraveltest.Client, code string, want ...string) {
	t.Helper()

	if got := readyPlayers(player, code); !slices.Equal(got, want) {
		t.Errorf("want %q ready, got %q", want, got)
	}
}

func TestPlayersSetAndUnsetReady(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	assertReady(t, dana, code)

	setReady(noa, code).AssertRedirect("/rooms/" + code).AssertValid()
	assertReady(t, dana, code, "Noa")

	unsetReady(noa, code).AssertValid()
	assertReady(t, dana, code)
}

func start(player *laraveltest.Client, code string) *webtest.Response {
	return player.From("/rooms/"+code).Post("/rooms/"+code+"/matches", nil)
}

type shownMatch struct {
	ID    int64 `json:"id"`
	Board struct {
		Squares [9]*int `json:"squares"`
		Turn    *int    `json:"turn"`
		Line    []int   `json:"line"`
	} `json:"board"`
	Finished    bool          `json:"finished"`
	Step        int           `json:"step"`
	SecondsLeft *float64      `json:"seconds_left"`
	Players     []shownPlayer `json:"players"`
}

type shownPlayer struct {
	Seat     int     `json:"seat"`
	Nickname string  `json:"nickname"`
	You      bool    `json:"you"`
	Outcome  *string `json:"outcome"`
}

// matchIn is the Match the Room shows this Player, or nil.
func matchIn(player *laraveltest.Client, code string) *shownMatch {
	return player.Get("/rooms/" + code).Prop[*shownMatch]("room.match")
}

func TestTheHostStartsAMatchOnceTheOtherPlayerIsReady(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	setReady(noa, code)

	start(dana, code).AssertRedirect("/rooms/" + code).AssertValid()

	for _, player := range []*laraveltest.Client{dana, noa} {
		match := matchIn(player, code)
		if match == nil || match.Finished || match.Board.Turn == nil || match.Board.Squares != [9]*int{} {
			t.Fatalf("want an empty board in play, got %+v", match)
		}
		player.Get("/rooms/"+code).AssertProp("room.playing", true)
	}
	dana.AssertDatabaseHas("matches", db.Values{
		"room_id": roomWithCode(t, dana, code).ID, "game_id": "tic-tac-toe", "status": "playing",
	})
	dana.AssertDatabaseHas("match_players", db.Values{"nickname": "Noa"})
	assertReady(t, dana, code)
}

// assertStartRefused checks that nothing started and that the Player was told why.
func assertStartRefused(player *laraveltest.Client, code, message string) {
	start(player, code).AssertRedirect("/rooms/"+code).AssertInvalidMessage("start", message)
	player.AssertDatabaseCount("matches", 0)
}

func TestOnlyTheHostStarts(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	setReady(dana, code)
	setReady(noa, code)

	assertStartRefused(noa, code, "Only the Host can start a Match.")
	assertStartRefused(dana.NewBrowser(), code, "You aren't in this Room.")
}

func TestAMatchNeedsBothPlayers(t *testing.T) {
	dana := tests.New(t)
	code := createRoom(t, dana, "Dana")

	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", "Tic-Tac-Toe needs 2 Players.")
	assertStartRefused(dana, code, "Tic-Tac-Toe needs 2 Players.")
}

func TestAMatchNeedsTheOtherPlayerToBeReady(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	const waiting = "Not everyone who plays is ready."

	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", waiting)
	assertStartRefused(dana, code, waiting)

	setReady(noa, code)
	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", nil)
	// Only the Host is told, as only the Host starts.
	noa.Get("/rooms/"+code).AssertProp("room.start_refusal", nil)

	unsetReady(noa, code)
	assertStartRefused(dana, code, waiting)
}

func TestNeitherStartNorReadyWorksWhileAMatchIsPlayed(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	setReady(noa, code)
	start(dana, code).AssertValid()

	start(dana, code).AssertInvalidMessage("start", "A Match is being played.")
	setReady(noa, code).AssertInvalidMessage("ready", "A Match is being played.")

	dana.AssertDatabaseCount("matches", 1)
}

func TestTheTwoLongestInTheRoomPlayAndTheOthersDoNotSeeTheBoard(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	gil := dana.NewBrowser()
	joinRoom(gil, code, "Gil")
	setReady(noa, code)

	start(dana, code).AssertValid()

	gil.Get("/rooms/"+code).AssertProp("room.playing", true).AssertProp("room.match", nil)
	var nicknames []string
	for _, player := range matchIn(dana, code).Players {
		nicknames = append(nicknames, player.Nickname)
	}
	slices.Sort(nicknames)
	if !slices.Equal(nicknames, []string{"Dana", "Noa"}) {
		t.Errorf("want Dana and Noa to play, got %q", nicknames)
	}
}

func TestAGameWithoutRulesCannotBeStarted(t *testing.T) {
	dana := tests.New(t)
	// A made-up Game, as every Game that opens a Room has its rules.
	services.From(dana.Context()).Games = games.Catalog{
		{ID: "made-up", Name: "Made Up", Section: games.Multiplayer, MinPlayers: 2, MaxPlayers: 2, Playable: true},
	}
	code := dana.Post("/rooms", url.Values{"game": {"made-up"}, "nickname": {"Dana"}}).
		Prop[string]("room.code")

	assertStartRefused(dana, code, "This Game can't be played yet.")
}

func take(player *laraveltest.Client, code string, square int) *webtest.Response {
	return player.From("/rooms/"+code).
		Post("/rooms/"+code+"/choices", url.Values{"choice": {strconv.Itoa(square)}})
}

// newMatch readies Noa, has Dana start, and returns the two in the order of their Turns.
func newMatch(t *testing.T, dana, noa *laraveltest.Client, code string) (first, second *laraveltest.Client) {
	t.Helper()

	setReady(noa, code).AssertValid()
	start(dana, code).AssertValid()

	match := matchIn(dana, code)
	for _, player := range match.Players {
		if player.You && player.Seat == *match.Board.Turn {
			return dana, noa
		}
	}

	return noa, dana
}

// takeInTurns has the two take these squares, the first of them first.
func takeInTurns(first, second *laraveltest.Client, code string, squares ...int) {
	for turn, square := range squares {
		player := first
		if turn%2 == 1 {
			player = second
		}
		take(player, code, square).AssertValid()
	}
}

// outcome is what the Match the Room shows says became of this Player.
func outcome(t *testing.T, player *laraveltest.Client, code string) string {
	t.Helper()

	for _, seated := range matchIn(player, code).Players {
		if seated.You && seated.Outcome != nil {
			return *seated.Outcome
		}
	}

	return ""
}

func TestPlayersTakeSquaresInTurns(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, second := newMatch(t, dana, noa, code)
	mine := *matchIn(first, code).Board.Turn

	take(first, code, 4).AssertRedirect("/rooms/" + code).AssertValid()

	board := matchIn(second, code).Board
	if board.Squares[4] == nil || *board.Squares[4] != mine {
		t.Errorf("want the first seat on square 4, got %v", board.Squares)
	}
	if *board.Turn == mine {
		t.Error("want the Turn to pass on")
	}
}

func TestAWonMatchIsShownRecordedAndResetsReady(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, second := newMatch(t, dana, noa, code)

	takeInTurns(first, second, code, 0, 3, 1, 4, 2)

	for player, want := range map[*laraveltest.Client]string{first: "won", second: "lost"} {
		match := matchIn(player, code)
		if !match.Finished || match.Board.Turn != nil || !slices.Equal(match.Board.Line, []int{0, 1, 2}) {
			t.Errorf("want the finished board with the top row, got %+v", match)
		}
		if got := outcome(t, player, code); got != want {
			t.Errorf("want %q, got %q", want, got)
		}
		player.Get("/rooms/"+code).AssertProp("room.playing", false)
	}
	dana.AssertDatabaseHas("matches", db.Values{"status": "finished"})
	dana.AssertDatabaseHas("match_players", db.Values{"score": 1, "outcome": "won"})
	dana.AssertDatabaseHas("match_players", db.Values{"score": 0, "outcome": "lost"})
	assertReady(t, dana, code)

	take(second, code, 8).AssertInvalidMessage("choice", "That Match is over.")
}

func TestAFullBoardWithoutALineIsADraw(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, second := newMatch(t, dana, noa, code)

	takeInTurns(first, second, code, 0, 1, 2, 4, 3, 5, 7, 6, 8)

	for _, player := range []*laraveltest.Client{first, second} {
		if got := outcome(t, player, code); got != "draw" {
			t.Errorf("want a draw, got %q", got)
		}
	}
	dana.AssertDatabaseMissing("match_players", db.Values{"outcome": "won"})
}

func TestASquareThatCannotBeTakenIsRefused(t *testing.T) {
	for name, attempt := range map[string]struct {
		second  bool
		square  int
		message string
	}{
		"out of Turn":            {false, 0, "It isn't your Turn."},
		"a taken square":         {true, 4, "That square is already taken."},
		"a square past the last": {true, 9, "There is no such square."},
	} {
		t.Run(name, func(t *testing.T) {
			dana, noa, code := ticTacToeRoom(t)
			first, second := newMatch(t, dana, noa, code)
			take(first, code, 4).AssertValid()
			before := matchIn(dana, code).Board

			player := first
			if attempt.second {
				player = second
			}
			take(player, code, attempt.square).
				AssertRedirect("/rooms/"+code).
				AssertInvalidMessage("choice", attempt.message)

			if after := matchIn(dana, code).Board; !reflect.DeepEqual(after, before) {
				t.Errorf("want the board unchanged, got %+v", after)
			}
		})
	}
}

func TestOnlyThoseInTheMatchTakeSquares(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	const notPlaying = "You aren't playing this Match."

	take(dana, code, 0).AssertInvalidMessage("choice", notPlaying)

	gil := dana.NewBrowser()
	joinRoom(gil, code, "Gil")
	newMatch(t, dana, noa, code)

	take(gil, code, 0).AssertInvalidMessage("choice", notPlaying)
	take(dana.NewBrowser(), code, 0).AssertInvalidMessage("choice", notPlaying)

	if board := matchIn(dana, code).Board; board.Squares != [9]*int{} {
		t.Errorf("want an empty board, got %v", board.Squares)
	}
}

func TestAChoiceWithoutASquareIsRefused(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, _ := newMatch(t, dana, noa, code)

	first.Post("/rooms/"+code+"/choices", url.Values{}).AssertInvalid("choice")
}

func TestARandomPlayerStartsTheFirstMatch(t *testing.T) {
	started := map[string]bool{}

	// Twenty first Matches all started by the same one of two is a one in 500,000 chance.
	for range 20 {
		dana, noa, code := ticTacToeRoom(t)
		if first, _ := newMatch(t, dana, noa, code); first == dana {
			started["Dana"] = true
		} else {
			started["Noa"] = true
		}
		if len(started) == 2 {
			return
		}
	}

	t.Errorf("want either Player to start, only %v did", started)
}

func TestTwoPlayersAlternateWhoStartsOnRematches(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, second := newMatch(t, dana, noa, code)

	for range 3 {
		takeInTurns(first, second, code, 0, 3, 1, 4, 2)
		nextFirst, nextSecond := newMatch(t, dana, noa, code)
		if nextFirst != second {
			t.Fatal("want the other Player to start the rematch")
		}
		first, second = nextFirst, nextSecond
	}
}

func TestAnAccountIsRecordedAndAlternatesToo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	dana := client.ActingAs(&user)
	code := createRoom(t, dana, "")
	noa := dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()

	first, second := newMatch(t, dana, noa, code)
	takeInTurns(first, second, code, 0, 3, 1, 4, 2)
	rematchFirst, _ := newMatch(t, dana, noa, code)

	if rematchFirst != second {
		t.Error("want the other Player to start the rematch")
	}
	client.AssertDatabaseHas("match_players", db.Values{"user_id": user.ID, "guest_key": nil, "nickname": "Dana"})
}
