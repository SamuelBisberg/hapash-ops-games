package feature_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"app/support/games"
)

func lowestUnique(seats ...int) games.State {
	return games.LowestUniqueNumberRules{}.Begin(seats)
}

// pickRound has the seats pick these numbers, the first number for seat 0 and so on.
// A seat with 0 doesn't pick.
func pickRound(t *testing.T, state games.State, numbers ...int) {
	t.Helper()

	for seat, number := range numbers {
		if number == 0 {
			continue
		}
		if err := state.Choose(seat, number); err != nil {
			t.Fatalf("seat %d picking %d: %v", seat, number, err)
		}
	}
}

func lowestUniqueView(state games.State, seat int) games.LowestUniqueNumberView {
	return state.View(seat).(games.LowestUniqueNumberView)
}

// points is what each seat has scored so far.
func points(state games.State) []int {
	var points []int
	for _, seat := range lowestUniqueView(state, 0).Seats {
		points = append(points, seat.Score)
	}

	return points
}

func TestTheLowestNumberThatOnlyOneSeatPickedScores(t *testing.T) {
	for name, round := range map[string]struct {
		picks []int
		want  []int
	}{
		"all different":            {[]int{5, 2, 9}, []int{0, 1, 0}},
		"the lowest is shared":     {[]int{1, 1, 30}, []int{0, 0, 1}},
		"every number is shared":   {[]int{4, 4, 7, 7}, []int{0, 0, 0, 0}},
		"shared above the winner":  {[]int{8, 3, 8}, []int{0, 1, 0}},
		"three of a lowest number": {[]int{2, 2, 2, 6, 5}, []int{0, 0, 0, 0, 1}},
	} {
		t.Run(name, func(t *testing.T) {
			state := lowestUnique([]int{0, 1, 2, 3, 4}[:len(round.picks)]...)

			pickRound(t, state, round.picks...)

			if got := points(state); !reflect.DeepEqual(got, round.want) {
				t.Errorf("points = %v, want %v", got, round.want)
			}
		})
	}
}

func TestLowestUniqueNumberRefusesAPickThatIsNotAllowed(t *testing.T) {
	const outOfRange games.Refusal = "Pick a number from 1 to 30."

	for name, attempt := range map[string]struct {
		picked       []int
		seat, number int
		message      games.Refusal
	}{
		"below the range":   {nil, 0, 0, outOfRange},
		"above the range":   {nil, 0, 31, outOfRange},
		"a second pick":     {[]int{4}, 0, 5, "You have already picked in this Round."},
		"the same again":    {[]int{4}, 0, 4, "You have already picked in this Round."},
		"from another seat": {nil, 3, 1, "You aren't playing this Match."},
	} {
		t.Run(name, func(t *testing.T) {
			state := lowestUnique(0, 1, 2)
			pickRound(t, state, attempt.picked...)
			before := state.View(attempt.seat)

			if err := state.Choose(attempt.seat, attempt.number); !errors.Is(err, attempt.message) {
				t.Errorf("want %q, got %v", attempt.message, err)
			}

			if after := state.View(attempt.seat); !reflect.DeepEqual(after, before) {
				t.Errorf("want the Match unchanged, got %+v", after)
			}
		})
	}
}

func TestBothEndsOfTheRangeCanBePicked(t *testing.T) {
	state := lowestUnique(0, 1, 2)

	pickRound(t, state, 1, 30)
}

// encoded is what a browser would be sent of a view or a summary.
func encoded(t *testing.T, value any) string {
	t.Helper()

	data, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

func TestNobodyElseSeesAPickWhileTheRoundIsOpen(t *testing.T) {
	// Two Matches that differ only in what seat 0 picked.
	one, other := lowestUnique(0, 1, 2), lowestUnique(0, 1, 2)
	pickRound(t, one, 17)
	pickRound(t, other, 23)

	for _, seat := range []int{1, 2} {
		if got, want := encoded(t, one.View(seat)), encoded(t, other.View(seat)); got != want {
			t.Errorf("seat %d can tell the picks apart: %s and %s", seat, got, want)
		}
	}
	if got, want := encoded(t, one.Summary()), encoded(t, other.Summary()); got != want {
		t.Errorf("the summary tells the picks apart: %s and %s", got, want)
	}

	if pick := lowestUniqueView(one, 0).Pick; pick == nil || *pick != 17 {
		t.Errorf("want a seat to see its own pick, got %v", pick)
	}
	var picked []bool
	for _, seat := range lowestUniqueView(one, 1).Seats {
		picked = append(picked, seat.Picked)
	}
	if want := []bool{true, false, false}; !reflect.DeepEqual(picked, want) {
		t.Errorf("who has picked = %v, want %v", picked, want)
	}
}

func TestARoundEndsWhenAllHavePickedAndThenShowsThePicks(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 5, 2)
	if view := lowestUniqueView(state, 0); view.Round != 1 || view.Rounds != 5 || len(view.History) != 0 {
		t.Fatalf("want the first of 5 Rounds still open, got %+v", view)
	}
	step := state.Step()

	pickRound(t, state, 0, 0, 5)

	view := lowestUniqueView(state, 0)
	if view.Round != 2 || view.Pick != nil || state.Step() == step {
		t.Errorf("want the second Round open with nothing picked, got %+v", view)
	}
	for _, want := range []string{`"picks":{"0":5,"1":2,"2":5}`, `"winner":1`} {
		if got := encoded(t, view.History); !strings.Contains(got, want) {
			t.Errorf("history = %s, want %s", got, want)
		}
	}
}

// playRounds plays whole Rounds, each given as the number every seat picks.
func playRounds(t *testing.T, state games.State, rounds ...[]int) {
	t.Helper()

	for _, picks := range rounds {
		pickRound(t, state, picks...)
	}
}

func assertResults(t *testing.T, state games.State, want ...games.Result) {
	t.Helper()

	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

// Rounds of three seats that the named seat scores, or that nobody does.
var (
	seat0Scores = []int{1, 2, 3}
	seat1Scores = []int{2, 1, 3}
	seat2Scores = []int{2, 3, 1}
	nobody      = []int{4, 4, 4}
)

func TestMostPointsWinsAfterFiveRounds(t *testing.T) {
	state := lowestUnique(0, 1, 2)

	playRounds(t, state, seat1Scores, seat0Scores, seat1Scores, nobody)
	assertResults(t, state)

	playRounds(t, state, seat2Scores)
	assertResults(t, state,
		games.Result{Seat: 0, Score: 1, Outcome: games.Lost},
		games.Result{Seat: 1, Score: 2, Outcome: games.Won},
		games.Result{Seat: 2, Score: 1, Outcome: games.Lost},
	)
	if err := state.Choose(0, 1); !errors.Is(err, games.Refusal("That Match is over.")) {
		t.Errorf("want a pick after the last Round refused, got %v", err)
	}
	if view := lowestUniqueView(state, 0); view.Round != 5 || len(view.History) != 5 {
		t.Errorf("want all 5 Rounds shown, got %+v", view)
	}
}

func TestPlayersWithTheMostPointsShareTheWin(t *testing.T) {
	state := lowestUnique(0, 1, 2)

	playRounds(t, state, seat0Scores, seat2Scores, seat0Scores, seat2Scores, nobody)

	assertResults(t, state,
		games.Result{Seat: 0, Score: 2, Outcome: games.Won},
		games.Result{Seat: 1, Outcome: games.Lost},
		games.Result{Seat: 2, Score: 2, Outcome: games.Won},
	)
}

func TestAMatchWithNoPointsIsADraw(t *testing.T) {
	state := lowestUnique(0, 1, 2)

	playRounds(t, state, nobody, nobody, nobody, nobody, nobody)

	assertResults(t, state,
		games.Result{Seat: 0, Outcome: games.Draw},
		games.Result{Seat: 1, Outcome: games.Draw},
		games.Result{Seat: 2, Outcome: games.Draw},
	)
}

func TestWithoutAPenaltyRunningOutOnlySkipsThePick(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 0, 9, 9)
	step := state.Step()

	state.Expire(games.NoPenalty)

	view := lowestUniqueView(state, 0)
	if view.Round != 2 || state.Step() == step || len(view.History[0].Picks) != 2 || view.History[0].Winner != nil {
		t.Fatalf("want the Round over without a pick of seat 0's, got %+v", view)
	}
	pickRound(t, state, seat0Scores...)
	if got := points(state); !reflect.DeepEqual(got, []int{1, 0, 0}) {
		t.Errorf("want seat 0 to go on playing, got the points %v", got)
	}
}

func TestRoundsThatNobodyPicksInEndInADraw(t *testing.T) {
	state := lowestUnique(0, 1, 2)

	for range 5 {
		state.Expire(games.NoPenalty)
	}

	assertResults(t, state,
		games.Result{Seat: 0, Outcome: games.Draw},
		games.Result{Seat: 1, Outcome: games.Draw},
		games.Result{Seat: 2, Outcome: games.Draw},
	)
}

func TestWithThePenaltyRunningOutPutsASeatOut(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 0, 8, 9)

	state.Expire(games.LosePenalty)

	view := lowestUniqueView(state, 0)
	if !view.Seats[0].Out || view.Seats[1].Out || view.Seats[2].Out {
		t.Fatalf("want only seat 0 out, got %+v", view.Seats)
	}
	if got := points(state); !reflect.DeepEqual(got, []int{0, 1, 0}) {
		t.Errorf("want the picks that were made to count, got the points %v", got)
	}
	if err := state.Choose(0, 1); !errors.Is(err, games.Refusal("You are out of this Match.")) {
		t.Errorf("want a seat that is out refused, got %v", err)
	}

	// The two that remain end a Round between them.
	pickRound(t, state, 0, 2, 3)
	if view := lowestUniqueView(state, 1); view.Round != 3 {
		t.Errorf("want the third Round, got %+v", view)
	}
}

func TestASeatThatIsOutLosesHoweverManyPointsItHad(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	playRounds(t, state, seat0Scores, seat0Scores, seat0Scores, seat1Scores)
	pickRound(t, state, 0, 4, 4)

	state.Expire(games.LosePenalty)

	assertResults(t, state,
		games.Result{Seat: 0, Score: 3, Outcome: games.Lost},
		games.Result{Seat: 1, Score: 1, Outcome: games.Won},
		games.Result{Seat: 2, Outcome: games.Lost},
	)
}

func TestTheLastSeatInWins(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 0, 0, 6)

	state.Expire(games.LosePenalty)

	assertResults(t, state,
		games.Result{Seat: 0, Outcome: games.Lost},
		games.Result{Seat: 1, Outcome: games.Lost},
		games.Result{Seat: 2, Score: 1, Outcome: games.Won},
	)
}

func TestSeatsAllPutOutAtOnceDraw(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	// Seat 0 goes first, and is not part of the draw.
	state.Remove(0)

	state.Expire(games.LosePenalty)

	assertResults(t, state,
		games.Result{Seat: 0, Outcome: games.Lost},
		games.Result{Seat: 1, Outcome: games.Draw},
		games.Result{Seat: 2, Outcome: games.Draw},
	)
}

func TestARemovedSeatIsOutAndItsPickDoesNotCount(t *testing.T) {
	state := lowestUnique(0, 1, 2, 3)
	pickRound(t, state, 1, 5, 5)

	state.Remove(0)
	// Again changes nothing.
	state.Remove(0)

	if view := lowestUniqueView(state, 1); view.Round != 1 || !view.Seats[0].Out || view.Seats[0].Picked {
		t.Fatalf("want the Round still open for seat 3, got %+v", view)
	}
	pickRound(t, state, 0, 0, 0, 7)

	round := lowestUniqueView(state, 1).History[0]
	if _, counted := round.Picks[0]; counted || round.Winner == nil || *round.Winner != 3 {
		t.Errorf("want seat 3 to score and seat 0's pick left out, got %+v", round)
	}
}

func TestRemovingTheSeatThatWasStillToPickEndsTheRound(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 0, 3, 5)
	step := state.Step()

	state.Remove(0)

	if view := lowestUniqueView(state, 1); view.Round != 2 || state.Step() == step {
		t.Errorf("want the next Round, got %+v", view)
	}
	if got := points(state); !reflect.DeepEqual(got, []int{0, 1, 0}) {
		t.Errorf("points = %v", got)
	}
}

func TestRemovingAllButOneSeatGivesItTheMatch(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	pickRound(t, state, 0, 0, 4)

	state.Remove(0)
	state.Remove(1)

	assertResults(t, state,
		games.Result{Seat: 0, Outcome: games.Lost},
		games.Result{Seat: 1, Outcome: games.Lost},
		games.Result{Seat: 2, Outcome: games.Won},
	)
	if view := lowestUniqueView(state, 0); len(view.History) != 0 {
		t.Errorf("want the picks of a Round that didn't end kept secret, got %+v", view.History)
	}
}

func TestTheSummaryIsTheRoundAndTheLeaders(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	assertSummary(t, state, 1, 0)

	playRounds(t, state, seat1Scores)
	assertSummary(t, state, 2, 1, 1)

	playRounds(t, state, seat2Scores)
	assertSummary(t, state, 3, 1, 1, 2)

	// A seat that is out leads nothing.
	state.Remove(1)
	assertSummary(t, state, 3, 1, 2)
}

func assertSummary(t *testing.T, state games.State, round, points int, leaders ...int) {
	t.Helper()

	want := games.Summary{Progress: fmt.Sprintf("Round %d of 5", round), Leaders: leaders, Points: points}
	if got := state.Summary(); !reflect.DeepEqual(got, want) {
		t.Errorf("summary = %+v, want %+v", got, want)
	}
}

func TestAStoredLowestUniqueNumberMatchReadsBackAsItWas(t *testing.T) {
	state := lowestUnique(0, 1, 2)
	playRounds(t, state, seat1Scores)
	state.Remove(0)
	pickRound(t, state, 0, 12)

	stored, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := games.LowestUniqueNumberRules{}.Load(stored)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := encoded(t, loaded.View(1)), encoded(t, state.View(1)); got != want {
		t.Errorf("view = %s, want %s", got, want)
	}
}
