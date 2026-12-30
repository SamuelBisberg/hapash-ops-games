package feature_test

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"

	"app/support/games"
)

// mark has the two seats of a Tic-Tac-Toe Match take these squares in Turns, the
// first seat first. The squares count from 0, along the rows.
func mark(t *testing.T, state games.State, seats []int, squares ...int) {
	t.Helper()

	for turn, square := range squares {
		if err := state.Choose(seats[turn%2], square); err != nil {
			t.Fatalf("taking square %d: %v", square, err)
		}
	}
}

func TestTicTacToeIsWonWithThreeInALine(t *testing.T) {
	for name, squares := range map[string][]int{
		"the top row":     {0, 3, 1, 4, 2},
		"the last column": {2, 0, 5, 1, 8},
		"a diagonal":      {0, 1, 4, 2, 8},
		"the last square": {1, 0, 2, 4, 3, 6, 5, 7, 8},
	} {
		t.Run(name, func(t *testing.T) {
			state := games.TicTacToeRules{}.Begin([]int{0, 1})

			mark(t, state, []int{0, 1}, squares[:len(squares)-1]...)
			if got := state.Results(); got != nil {
				t.Fatalf("want no results yet, got %+v", got)
			}
			if err := state.Choose(0, squares[len(squares)-1]); err != nil {
				t.Fatal(err)
			}

			want := []games.Result{{Seat: 0, Score: 1, Outcome: games.Won}, {Seat: 1, Score: 0, Outcome: games.Lost}}
			if got := state.Results(); !reflect.DeepEqual(got, want) {
				t.Errorf("results = %+v, want %+v", got, want)
			}
		})
	}
}

func TestTicTacToeIsADrawWhenTheSquaresRunOut(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})

	mark(t, state, []int{0, 1}, 0, 1, 2, 4, 3, 5, 7, 6, 8)

	want := []games.Result{{Seat: 0, Outcome: games.Draw}, {Seat: 1, Outcome: games.Draw}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

func TestTicTacToeRefusesAChoiceThatIsNotAllowed(t *testing.T) {
	for name, attempt := range map[string]struct {
		marked       []int
		seat, square int
		message      games.Refusal
	}{
		"out of Turn":               {nil, 1, 0, "It isn't your Turn."},
		"twice in a row":            {[]int{0}, 0, 1, "It isn't your Turn."},
		"a taken square":            {[]int{4}, 1, 4, "That square is already taken."},
		"a square past the last":    {nil, 0, 9, "There is no such square."},
		"a square before the first": {nil, 0, -1, "There is no such square."},
		"from another seat":         {nil, 2, 0, "You aren't playing this Match."},
		"after the Match":           {[]int{0, 3, 1, 4, 2}, 1, 8, "That Match is over."},
	} {
		t.Run(name, func(t *testing.T) {
			state := games.TicTacToeRules{}.Begin([]int{0, 1})
			mark(t, state, []int{0, 1}, attempt.marked...)
			before := state.View(0)

			if err := state.Choose(attempt.seat, attempt.square); !errors.Is(err, attempt.message) {
				t.Errorf("want %q, got %v", attempt.message, err)
			}

			if after := state.View(0); !reflect.DeepEqual(after, before) {
				t.Errorf("want the Match unchanged, got %+v", after)
			}
		})
	}
}

func TestTicTacToeIsLostByTheSeatThatIsRemoved(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})
	mark(t, state, []int{0, 1}, 0)

	state.Remove(1)

	want := []games.Result{{Seat: 0, Score: 1, Outcome: games.Won}, {Seat: 1, Outcome: games.Lost}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

func TestATicTacToeSeatThatRunsOutOfTimeLosesWithThePenalty(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})
	mark(t, state, []int{0, 1}, 0)

	state.Expire(games.LosePenalty)

	want := []games.Result{{Seat: 0, Score: 1, Outcome: games.Won}, {Seat: 1, Outcome: games.Lost}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

// turnOf is the seat to choose next.
func turnOf(t *testing.T, state games.State) int {
	t.Helper()

	turn := state.View(0).(games.TicTacToeView).Turn
	if turn == nil {
		t.Fatal("want a Match still being played")
	}

	return *turn
}

func TestTheTicTacToeTurnPassesWithoutAPenalty(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})
	ended := state.Step()

	state.Expire(games.NoPenalty)

	if got := turnOf(t, state); got != 1 {
		t.Errorf("want seat 1 to choose, got %d", got)
	}
	if state.Step() == ended {
		t.Error("want a new Turn")
	}
}

func TestThreeTicTacToeTurnsInARowWithoutAChoiceAreADraw(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})

	state.Expire(games.NoPenalty)
	state.Expire(games.NoPenalty)
	// A choice starts the count again.
	mark(t, state, []int{0, 1}, 4)
	state.Expire(games.NoPenalty)
	state.Expire(games.NoPenalty)
	if got := state.Results(); got != nil {
		t.Fatalf("want no results yet, got %+v", got)
	}
	state.Expire(games.NoPenalty)

	want := []games.Result{{Seat: 0, Outcome: games.Draw}, {Seat: 1, Outcome: games.Draw}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

func TestATimeLimitChangesNothingAfterATicTacToeMatch(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})
	mark(t, state, []int{0, 1}, 0, 3, 1, 4, 2)
	before, ended := state.Results(), state.Step()

	state.Expire(games.LosePenalty)

	if got := state.Results(); !reflect.DeepEqual(got, before) {
		t.Errorf("results = %+v, want %+v", got, before)
	}
	if state.Step() != ended {
		t.Error("want no new Turn")
	}
}

func TestAStoredTicTacToeMatchReadsBackAsItWas(t *testing.T) {
	state := games.TicTacToeRules{}.Begin([]int{0, 1})
	mark(t, state, []int{0, 1}, 4, 0, 8)

	stored, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := games.TicTacToeRules{}.Load(stored)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(loaded.View(0), state.View(0)) {
		t.Errorf("view = %+v, want %+v", loaded.View(0), state.View(0))
	}
}
