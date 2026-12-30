package feature_test

import (
	"encoding/json/v2"
	"net/url"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/support/games"
	"app/tests"
)

// openRules let any seat choose at any time, and take no notice of one that is removed.
type openRules struct{}

type openState struct {
	Chosen int `json:"chosen"`
}

func (openRules) Begin([]int) games.State { return &openState{} }

func (openRules) Load(stored []byte) (games.State, error) {
	var state openState

	return &state, json.Unmarshal(stored, &state)
}

func (s *openState) Choose(int, int) error  { s.Chosen++; return nil }
func (s *openState) Expire(games.Penalty)   {}
func (s *openState) Step() int              { return 0 }
func (s *openState) Remove(int)             {}
func (s *openState) View(int) any           { return s }
func (s *openState) Summary() games.Summary { return games.Summary{} }
func (s *openState) Results() []games.Result {
	return nil
}

// A Match of more than two goes on without a Player who leaves it.
func TestAPlayerWhoLeftCannotChooseWhileWaitingToComeBack(t *testing.T) {
	dana := tests.New(t)
	catalog := slices.Clone(games.All)
	for i := range catalog {
		if catalog[i].ID == games.LowestUniqueNumber {
			catalog[i].Rules = openRules{}
		}
	}
	services.From(dana.Context()).Games = catalog
	code := dana.Post("/rooms", url.Values{"game": {"lowest-unique-number"}, "nickname": {"Dana"}}).
		Prop[string]("room.code")
	noa, gil := dana.NewBrowser(), dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	joinRoom(gil, code, "Gil").AssertValid()
	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	start(dana, code).AssertValid()

	leave(t, gil, code, "Gil").AssertValid()
	assertAsked(joinRoom(gil, code, "Gil"), code)

	take(gil, code, 1).AssertInvalidMessage("choice", "You aren't playing this Match.")
	take(noa, code, 1).AssertValid()
}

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
	// Only two Turns can pass before both are gone, and it takes three to end the Match.
	dana, noa, code := timedRoom(t, 60, "none")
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

// Nothing runs on a timer, so it can be long after both that anyone looks.
func TestAMatchThatALimitEndedBeforeEveryoneLeftIsFinished(t *testing.T) {
	for penalty, outcomes := range map[string][]string{"lose": {"lost", "won"}, "none": {"draw", "draw"}} {
		t.Run(penalty, func(t *testing.T) {
			dana, noa, code := timedRoom(t, 30, penalty)
			newMatch(t, dana, noa, code)

			dana.Travel(3 * time.Minute)
			joinRoom(dana.NewBrowser(), code, "Gil").AssertValid()

			dana.AssertDatabaseHas("matches", db.Values{"status": "finished", "deadline": nil})
			for seat, outcome := range outcomes {
				dana.AssertDatabaseHas("match_players", db.Values{"seat": seat, "outcome": outcome})
			}
		})
	}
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

// Their old seat stays in the Match, but it is no longer theirs to play.
func TestAPlayerWhoLeftAndWasLetBackInIsShownAsJoiningTheNextMatch(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana, noa, gil := players[0], players[1], players[2]
	startLowestUnique(players, code)
	leave(t, gil, code, "Gil").AssertValid()
	dana.Travel(time.Second)
	assertAsked(joinRoom(gil, code, "Gil"), code)

	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).AssertValid()

	for _, member := range []*laraveltest.Client{dana, noa, gil} {
		assertWaitingForTheNextMatch(t, member, code, "Gil")
	}
}
