package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/support/games"
	"app/tests"
)

// lowestUniqueRoom is a Lowest Unique Number Room that Dana, its Host, Noa and Gil are
// in, whose clock stands still.
func lowestUniqueRoom(t *testing.T) (players []*laraveltest.Client, code string) {
	t.Helper()

	dana := tests.New(t)
	dana.FreezeSecond()
	code = dana.Post("/rooms", url.Values{"game": {"lowest-unique-number"}, "nickname": {"Dana"}}).
		AssertValid().
		Prop[string]("room.code")
	players = []*laraveltest.Client{dana, dana.NewBrowser(), dana.NewBrowser()}
	joinRoom(players[1], code, "Noa").AssertValid()
	joinRoom(players[2], code, "Gil").AssertValid()

	return players, code
}

// startLowestUnique readies the others and has Dana start.
func startLowestUnique(players []*laraveltest.Client, code string) {
	for _, player := range players[1:] {
		setReady(player, code).AssertValid()
	}
	start(players[0], code).AssertValid()
}

// pickAll has Dana, Noa and Gil pick these numbers. A Player with 0 doesn't pick.
func pickAll(players []*laraveltest.Client, code string, numbers ...int) {
	for i, number := range numbers {
		if number > 0 {
			take(players[i], code, number).AssertValid()
		}
	}
}

func boardOf(player *laraveltest.Client, code string) games.LowestUniqueNumberView {
	return player.Get("/rooms/" + code).Prop[games.LowestUniqueNumberView]("room.match.board")
}

// assertPoints checks the points of the Players of a Match, by their Nicknames.
func assertPoints(t *testing.T, player *laraveltest.Client, code string, want map[string]int) {
	t.Helper()

	match := player.Get("/rooms/" + code)
	points := map[int]int{}
	for _, seat := range match.Prop[games.LowestUniqueNumberView]("room.match.board").Seats {
		points[seat.Seat] = seat.Score
	}
	for _, seated := range match.Prop[[]shownPlayer]("room.match.players") {
		if got := points[seated.Seat]; got != want[seated.Nickname] {
			t.Errorf("want %d points for %s, got %d", want[seated.Nickname], seated.Nickname, got)
		}
	}
}

func assertOutcomesOf(t *testing.T, players []*laraveltest.Client, code string, want ...string) {
	t.Helper()

	for i, player := range players {
		if got := outcome(t, player, code); got != want[i] {
			t.Errorf("want Player %d to have %q, got %q", i, want[i], got)
		}
	}
}

func TestThreePlayersPlayFiveRoundsAndSeeWhoWon(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana := players[0]
	startLowestUnique(players, code)
	dana.Get("/rooms/"+code).
		AssertProp("room.playing", true).
		AssertProp("room.match.board.round", 1).
		AssertProp("room.match.seconds_left", 30)

	// Dana takes two Rounds, Noa two, and Noa the last.
	for _, round := range [][]int{{1, 2, 3}, {1, 2, 2}, {5, 4, 6}, {9, 7, 9}, {8, 3, 8}} {
		pickAll(players, code, round...)
	}

	dana.Get("/rooms/"+code).
		AssertProp("room.playing", false).
		AssertProp("room.match.finished", true)
	assertPoints(t, dana, code, map[string]int{"Dana": 2, "Noa": 3})
	assertOutcomesOf(t, players, code, "lost", "won", "lost")
	dana.AssertDatabaseHas("matches", db.Values{"game_id": "lowest-unique-number", "status": "finished"})
	dana.AssertDatabaseHas("match_players", db.Values{"nickname": "Noa", "score": 3, "outcome": "won"})
}

func TestAMatchNeedsThreePlayers(t *testing.T) {
	dana := tests.New(t)
	code := dana.Post("/rooms", url.Values{"game": {"lowest-unique-number"}, "nickname": {"Dana"}}).
		Prop[string]("room.code")
	noa := dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	setReady(noa, code).AssertValid()

	assertStartRefused(dana, code, "Lowest Unique Number needs 3 Players.")
}

func TestOnlyOneAllowedPickIsTakenInARound(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	startLowestUnique(players, code)
	noa := players[1]

	take(noa, code, 31).AssertInvalidMessage("choice", "Pick a number from 1 to 30.")
	take(noa, code, 0).AssertInvalidMessage("choice", "Pick a number from 1 to 30.")
	take(noa, code, 12).AssertValid()
	take(noa, code, 13).AssertInvalidMessage("choice", "You have already picked in this Round.")

	if pick := boardOf(noa, code).Pick; pick == nil || *pick != 12 {
		t.Errorf("want Noa's first pick to stand, got %v", pick)
	}
}

func TestAPickIsHiddenFromTheOthersUntilTheRoundEnds(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	startLowestUnique(players, code)

	pickAll(players, code, 17)

	for _, player := range players[1:] {
		board := player.Get("/rooms/" + code).Prop[map[string]any]("room.match.board")
		if board["pick"] != nil || len(board["history"].([]any)) != 0 {
			t.Errorf("want no sign of the pick, got %+v", board)
		}
		for _, seat := range board["seats"].([]any) {
			assertKeys(t, seat.(map[string]any), "out", "picked", "score", "seat")
		}
	}

	pickAll(players, code, 0, 20, 20)

	round := boardOf(players[1], code).History[0]
	if len(round.Picks) != 3 || round.Winner == nil || round.Picks[*round.Winner] != 17 {
		t.Errorf("want the picks shown, with 17 the winner, got %+v", round)
	}
}

func TestThereIsNoPenaltyByDefaultAndRunningOutSkipsThePick(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana := players[0]
	dana.Get("/rooms/"+code).AssertProp("room.penalty", "none")
	startLowestUnique(players, code)
	pickAll(players, code, 0, 4, 9)

	dana.Travel(30 * time.Second)

	dana.Get("/rooms/"+code).
		AssertProp("room.match.board.round", 2).
		AssertProp("room.match.seconds_left", 30)
	assertPoints(t, dana, code, map[string]int{"Noa": 1})
	take(dana, code, 1).AssertValid()
}

func TestAPickForARoundThatHasEndedIsRefused(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	startLowestUnique(players, code)
	step := matchIn(players[0], code).Step

	players[0].Travel(30 * time.Second)

	takeFor(players[0], code, 3, step).AssertInvalidMessage("choice", "Too late: the time ran out.")
	takeFor(players[0], code, 3, matchIn(players[0], code).Step).AssertValid()
}

func TestWithThePenaltyRunningOutPutsAPlayerOutAndTheMatchGoesOn(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana := players[0]
	changeSettings(dana, code, 30, "lose").AssertValid()
	startLowestUnique(players, code)
	pickAll(players, code, 0, 4, 9)

	dana.Travel(30 * time.Second)

	dana.Get("/rooms/"+code).AssertProp("room.playing", true)
	take(dana, code, 1).AssertInvalidMessage("choice", "You are out of this Match.")

	// Gil runs out next, which leaves Noa.
	pickAll(players, code, 0, 4)
	dana.Travel(30 * time.Second)

	dana.Get("/rooms/"+code).AssertProp("room.playing", false)
	assertOutcomesOf(t, players, code, "lost", "won", "lost")
}

func TestPlayersAllPutOutAtOnceDraw(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana := players[0]
	changeSettings(dana, code, 15, "lose").AssertValid()
	startLowestUnique(players, code)

	dana.Travel(15 * time.Second)

	assertOutcomesOf(t, players, code, "draw", "draw", "draw")
}

func TestAPlayerWhoLeavesLosesAndTheRestPlayOn(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana, noa, gil := players[0], players[1], players[2]
	startLowestUnique(players, code)
	pickAll(players, code, 5, 6)

	// Gil was the one still to pick, so the Round ends without them.
	leave(t, gil, code, "Gil").AssertValid()

	dana.Get("/rooms/"+code).
		AssertProp("room.playing", true).
		AssertProp("room.match.board.round", 2)
	assertPoints(t, dana, code, map[string]int{"Dana": 1})
	dana.AssertDatabaseMissing("match_players", db.Values{"outcome": "lost"})

	leave(t, noa, code, "Noa").AssertValid()

	dana.Get("/rooms/"+code).AssertProp("room.playing", false)
	if got := outcome(t, dana, code); got != "won" {
		t.Errorf("want the last Player in to win, got %q", got)
	}
	dana.AssertDatabaseHas("match_players", db.Values{"nickname": "Noa", "outcome": "lost"})
	dana.AssertDatabaseHas("match_players", db.Values{"nickname": "Gil", "outcome": "lost"})
}

func TestTheLiveListShowsTheRoundAndTheLeader(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	startLowestUnique(players, code)
	onlooker := players[0].NewBrowser()
	if got := onlyLive(t, onlooker).Progress; got != "Round 1 of 5" {
		t.Errorf("want the first Round, got %q", got)
	}
	assertScores(t, onlooker, "Dana", "Gil", "Noa")

	pickAll(players, code, 5, 2, 9)
	// A pick in the open Round changes nothing that the list shows.
	pickAll(players, code, 1)

	listed := onlyLive(t, onlooker)
	if listed.Game != "Lowest Unique Number" || listed.Progress != "Round 2 of 5" {
		t.Errorf("unexpected entry %+v", listed)
	}
	assertScores(t, onlooker, "Dana", "Gil", "Noa 1")
	for _, player := range listed.Players {
		if player.Leads != (player.Nickname == "Noa") {
			t.Errorf("want only Noa marked as leading, got %+v", listed.Players)
		}
	}

	// Dana takes a point too, so the lead is shared.
	pickAll(players, code, 0, 3, 3)

	assertScores(t, onlooker, "Dana 1", "Gil", "Noa 1")
}
