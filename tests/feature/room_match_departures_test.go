package feature_test

import (
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// assertWonByDefault checks that winner won the Match the Room shows, and the other lost it.
func assertWonByDefault(t *testing.T, winner *laraveltest.Client, code string) {
	t.Helper()

	winner.Get("/rooms/"+code).AssertProp("room.playing", false)
	if line := matchIn(winner, code).Board.Line; len(line) > 0 {
		t.Errorf("want nobody to have three in a line, got %v", line)
	}
	if got := outcome(t, winner, code); got != "won" {
		t.Errorf("want the Player who stayed to win, got %q", got)
	}
	winner.AssertDatabaseHas("match_players", db.Values{"outcome": "lost"})
}

// keepPlaying moves the clock on while dana's Lobby is open, taking a square on each of
// Dana's Turns, so that the Turns don't run out three in a row.
func keepPlaying(t *testing.T, dana *laraveltest.Client, code string, d time.Duration) {
	t.Helper()

	// None of these make a line with the others.
	squares := []int{0, 1, 5, 6}
	for range int(d / (10 * time.Second)) {
		dana.Travel(10 * time.Second)
		match := matchIn(dana, code)
		if match.Finished {
			return
		}
		for _, player := range match.Players {
			if player.You && player.Seat == *match.Board.Turn {
				take(dana, code, squares[0]).AssertValid()
				squares = squares[1:]
			}
		}
	}
}

func TestLeavingDuringAMatchLosesItWhateverThePenalty(t *testing.T) {
	for _, penalty := range []string{"lose", "none"} {
		t.Run(penalty, func(t *testing.T) {
			dana, noa, code := timedRoom(t, 30, penalty)
			newMatch(t, dana, noa, code)

			leave(t, noa, code, "Noa").AssertRedirectToRoute("home")

			assertWonByDefault(t, dana, code)
		})
	}
}

func TestGoingSilentDuringAMatchLosesIt(t *testing.T) {
	dana, noa, code := timedRoom(t, 60, "none")
	newMatch(t, dana, noa, code)

	// Noa's browser stops checking in.
	keepPlaying(t, dana, code, 3*time.Minute)

	assertWonByDefault(t, dana, code)
	assertLobby(t, dana, code, "Dana host you")
}

func TestBeingRemovedDuringAMatchLosesIt(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "none")
	newMatch(t, dana, noa, code)

	dana.Delete(playerPath(t, dana, code, "Noa")).AssertValid()

	assertWonByDefault(t, dana, code)
}

func TestDeletingAnAccountDuringAMatchLosesIt(t *testing.T) {
	dana := tests.New(t)
	code := createRoom(t, dana, "Dana")
	user := dana.Create(factories.User, func(u *models.User) { u.Name = "Noa" })
	noa := dana.NewBrowser().ActingAs(&user)
	joinRoom(noa, code, "").AssertValid()
	newMatch(t, dana, noa, code)

	deleteAccount(noa, `{"password":"password"}`).AssertValid()

	assertWonByDefault(t, dana, code)
}

func TestAMatchThatEveryoneLeftIsAbandoned(t *testing.T) {
	dana, noa, code := timedRoom(t, 30, "lose")
	newMatch(t, dana, noa, code)

	// Both browsers are closed, and nobody looks for a while.
	dana.Travel(3 * time.Minute)
	gil := dana.NewBrowser()
	joinRoom(gil, code, "Gil").AssertValid()

	dana.AssertDatabaseHas("matches", db.Values{"status": "abandoned", "deadline": nil})
	dana.AssertDatabaseMissing("match_players", db.Values{"outcome": "won"})
	gil.Get("/rooms/"+code).AssertProp("room.playing", false)

	// Nor is it shown to a Player who comes back.
	joinRoom(noa, code, "Noa").AssertValid()
	noa.Get("/rooms/"+code).AssertProp("room.match", nil)
	setReady(noa, code).AssertValid()
	start(gil, code).AssertValid()
}

// A background tab may not look until after both a Player has gone and the other's Turn
// has run out. What happened first is applied first.
func TestAPlayerWhoWentBeforeTheTurnRanOutLoses(t *testing.T) {
	for range 40 {
		dana, noa, code := timedRoom(t, 60, "lose")
		setReady(noa, code).AssertValid()
		// Noa's browser stops checking in, 90 seconds before Dana starts.
		dana.Travel(90 * time.Second)
		start(dana, code).AssertValid()

		match := matchIn(dana, code)
		if !slices.ContainsFunc(match.Players, func(p shownPlayer) bool { return p.You && p.Seat == *match.Board.Turn }) {
			continue
		}

		// Noa was gone 30 seconds after the start, and Dana's Turn ran out at 60.
		dana.Travel(70 * time.Second)
		assertWonByDefault(t, dana, code)

		return
	}

	t.Error("want Dana to start one Match of 40")
}
