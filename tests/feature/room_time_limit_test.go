package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

// timedRoom is a Tic-Tac-Toe Room of Dana's and Noa's with these settings, whose clock
// stands still.
func timedRoom(t *testing.T, seconds int, penalty string) (dana, noa *laraveltest.Client, code string) {
	t.Helper()

	dana, noa, code = ticTacToeRoom(t)
	dana.FreezeSecond()
	changeSettings(dana, code, seconds, penalty).AssertValid()

	return dana, noa, code
}

func assertSecondsLeft(t *testing.T, player *laraveltest.Client, code string, want float64) {
	t.Helper()

	match := matchIn(player, code)
	if match.SecondsLeft == nil || *match.SecondsLeft != want {
		t.Errorf("want %v seconds left, got %v", want, match.SecondsLeft)
	}
}

func TestEachTurnGetsTheWholeTimeLimitAndShowsTheSecondsLeft(t *testing.T) {
	for _, seconds := range []int{15, 30, 60} {
		t.Run(strconv.Itoa(seconds), func(t *testing.T) {
			dana, noa, code := timedRoom(t, seconds, "lose")
			first, second := newMatch(t, dana, noa, code)
			assertSecondsLeft(t, first, code, float64(seconds))

			dana.Travel(10 * time.Second)
			assertSecondsLeft(t, second, code, float64(seconds-10))

			take(first, code, 4).AssertValid()
			assertSecondsLeft(t, second, code, float64(seconds))
		})
	}
}

func TestAFinishedMatchHasNoSecondsLeft(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "lose")
	first, second := newMatch(t, dana, noa, code)

	takeInTurns(first, second, code, 0, 3, 1, 4, 2)

	if left := matchIn(first, code).SecondsLeft; left != nil {
		t.Errorf("want no seconds left, got %v", *left)
	}
}

func assertOutcomes(t *testing.T, code string, first, second *laraveltest.Client, firsts, seconds string) {
	t.Helper()

	if got := outcome(t, first, code); got != firsts {
		t.Errorf("want the first to have %q, got %q", firsts, got)
	}
	if got := outcome(t, second, code); got != seconds {
		t.Errorf("want the second to have %q, got %q", seconds, got)
	}
}

func TestRunningOutOfTimeLosesTheMatchWithThePenalty(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "lose")
	first, second := newMatch(t, dana, noa, code)

	dana.Travel(29 * time.Second)
	first.Get("/rooms/"+code).AssertProp("room.playing", true)

	dana.Travel(time.Second)

	first.Get("/rooms/"+code).AssertProp("room.playing", false)
	assertOutcomes(t, code, first, second, "lost", "won")
	dana.AssertDatabaseHas("matches", db.Values{"status": "finished"})
}

// turn is the seat to choose next in the Room's Match.
func turn(t *testing.T, player *laraveltest.Client, code string) int {
	t.Helper()

	seat := matchIn(player, code).Board.Turn
	if seat == nil {
		t.Fatal("want a Match still being played")
	}

	return *seat
}

func TestWithoutAPenaltyTheTurnPassesWhenTimeRunsOut(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "none")
	first, second := newMatch(t, dana, noa, code)
	starter := turn(t, first, code)

	dana.Travel(30 * time.Second)

	if turn(t, first, code) == starter {
		t.Error("want the Turn to pass")
	}
	assertSecondsLeft(t, first, code, 30)
	take(second, code, 4).AssertValid()
}

func TestThreeTurnsInARowWithoutAChoiceEndInADraw(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "none")
	first, second := newMatch(t, dana, noa, code)

	for range 2 {
		dana.Travel(30 * time.Second)
		first.Get("/rooms/"+code).AssertProp("room.playing", true)
	}
	dana.Travel(30 * time.Second)

	assertOutcomes(t, code, first, second, "draw", "draw")
}

// Nothing runs on a timer, so a Turn starts when the last one's time ended, however
// long it is before anyone looks.
func TestTurnsThatRanOutWhileNobodyLookedAreAllApplied(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "none")
	first, second := newMatch(t, dana, noa, code)
	starter := turn(t, first, code)

	dana.Travel(70 * time.Second)

	if turn(t, first, code) != starter {
		t.Error("want two Turns to have passed")
	}
	assertSecondsLeft(t, first, code, 20)

	dana.Travel(25 * time.Second)

	assertOutcomes(t, code, first, second, "draw", "draw")
}

// takeFor sends a choice as the board does, naming the Turn it was made in.
func takeFor(player *laraveltest.Client, code string, square, step int) *webtest.Response {
	return player.From("/rooms/"+code).Post("/rooms/"+code+"/choices",
		url.Values{"choice": {strconv.Itoa(square)}, "step": {strconv.Itoa(step)}})
}

func TestAChoiceAfterTheTimeHasRunOutIsRefused(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "lose")
	first, _ := newMatch(t, dana, noa, code)

	dana.Travel(30 * time.Second)

	take(first, code, 4).AssertInvalidMessage("choice", "That Match is over.")
	if board := matchIn(dana, code).Board; board.Squares != [9]*int{} {
		t.Errorf("want an empty board, got %v", board.Squares)
	}
}

// By the time a late choice arrives, others looking at the Room may have moved it on.
func TestAChoiceForATurnThatHasPassedIsRefused(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "none")
	first, second := newMatch(t, dana, noa, code)
	step := matchIn(first, code).Step

	dana.Travel(30 * time.Second)

	takeFor(second, code, 4, step).AssertInvalidMessage("choice", "Too late: the time ran out.")
	takeFor(second, code, 4, matchIn(second, code).Step).AssertValid()
}

func TestWhatRanOutIsAppliedBeforeTheRoomIsChanged(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "lose")
	newMatch(t, dana, noa, code)

	dana.Travel(30 * time.Second)

	// Nobody has looked since, yet the Match is over.
	setReady(noa, code).AssertValid()
	start(dana, code).AssertValid()
}
