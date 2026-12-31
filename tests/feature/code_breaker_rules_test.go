package feature_test

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"

	"app/support/games"
)

// knownCode is Code Breaker with a secret the test chose.
func knownCode(code ...int) games.CodeBreakerRules {
	return games.CodeBreakerRules{Draw: func() [4]int { return [4]int(code) }}
}

func guess(t *testing.T, state games.State, pegs ...int) {
	t.Helper()

	if err := state.Choose(0, games.CodeBreakerChoice([4]int(pegs))); err != nil {
		t.Fatalf("guessing %v: %v", pegs, err)
	}
}

func codeBreakerView(state games.State) games.CodeBreakerView {
	return state.View(0).(games.CodeBreakerView)
}

func TestCodeBreakerDrawsASecretOfFourPegsInSixColoursAtRandom(t *testing.T) {
	codes := map[[4]int]bool{}

	for range 20 {
		state := games.CodeBreakerRules{}.Begin([]int{0})
		state.Remove(0)

		code := *codeBreakerView(state).Code
		for _, colour := range code {
			if colour < 0 || colour >= 6 {
				t.Fatalf("want one of 6 colours, got %v", code)
			}
		}
		codes[code] = true
	}

	if len(codes) == 1 {
		t.Error("want a secret drawn at random, got the same one every time")
	}
}

func TestCodeBreakerCluesCountEachPegOnce(t *testing.T) {
	for name, attempt := range map[string]struct {
		code, guess    []int
		exact, partial int
	}{
		"nothing right":                  {[]int{0, 1, 2, 3}, []int{4, 4, 5, 5}, 0, 0},
		"all right":                      {[]int{0, 1, 2, 3}, []int{0, 1, 2, 3}, 4, 0},
		"all misplaced":                  {[]int{0, 1, 2, 3}, []int{3, 2, 1, 0}, 0, 4},
		"some of each":                   {[]int{0, 1, 2, 3}, []int{0, 2, 4, 4}, 1, 1},
		"a colour guessed too often":     {[]int{0, 1, 2, 3}, []int{0, 0, 0, 0}, 1, 0},
		"a repeated colour in the code":  {[]int{0, 0, 1, 1}, []int{2, 2, 0, 0}, 0, 2},
		"an exact peg is not also moved": {[]int{0, 1, 1, 2}, []int{1, 1, 0, 0}, 1, 2},
	} {
		t.Run(name, func(t *testing.T) {
			state := knownCode(attempt.code...).Begin([]int{0})

			guess(t, state, attempt.guess...)

			want := []games.CodeBreakerGuess{{Pegs: [4]int(attempt.guess), Exact: attempt.exact, Partial: attempt.partial}}
			if got := codeBreakerView(state).Guesses; !reflect.DeepEqual(got, want) {
				t.Errorf("guesses = %+v, want %+v", got, want)
			}
		})
	}
}

func TestCodeBreakerKeepsTheSecretUntilTheMatchIsOver(t *testing.T) {
	state := knownCode(0, 1, 2, 3).Begin([]int{0})
	guess(t, state, 5, 5, 5, 5)

	if code := codeBreakerView(state).Code; code != nil {
		t.Errorf("want the secret kept, got %v", code)
	}
	if got := state.Results(); got != nil {
		t.Errorf("want no results yet, got %+v", got)
	}
}

func TestCodeBreakerIsWonByGuessingTheCodeAndScoresTheGuesses(t *testing.T) {
	state := knownCode(0, 1, 2, 3).Begin([]int{0})
	guess(t, state, 5, 5, 5, 5)
	guess(t, state, 0, 1, 2, 3)

	want := []games.Result{{Seat: 0, Score: 2, Outcome: games.Won}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
	if got := codeBreakerView(state).Code; got == nil || *got != [4]int{0, 1, 2, 3} {
		t.Errorf("want the code shown, got %v", got)
	}
}

func TestCodeBreakerIsLostAfterTenWrongGuesses(t *testing.T) {
	state := knownCode(0, 1, 2, 3).Begin([]int{0})
	for range 9 {
		guess(t, state, 5, 5, 5, 5)
	}
	if got := state.Results(); got != nil {
		t.Fatalf("want a tenth guess, got %+v", got)
	}

	guess(t, state, 5, 5, 5, 5)

	want := []games.Result{{Seat: 0, Score: 10, Outcome: games.Lost}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
	if codeBreakerView(state).Code == nil {
		t.Error("want the code revealed")
	}
}

func TestCodeBreakerRefusesWhatCannotBeGuessed(t *testing.T) {
	for name, attempt := range map[string]struct {
		seat, choice int
		over         bool
	}{
		"another seat":                      {seat: 1},
		"a choice below the first guess":    {choice: -1},
		"a choice past the last guess":      {choice: 6 * 6 * 6 * 6},
		"a guess after the Match has ended": {over: true},
	} {
		t.Run(name, func(t *testing.T) {
			state := knownCode(0, 1, 2, 3).Begin([]int{0})
			if attempt.over {
				guess(t, state, 0, 1, 2, 3)
			}
			before := len(codeBreakerView(state).Guesses)

			err := state.Choose(attempt.seat, attempt.choice)

			var refusal games.Refusal
			if !errors.As(err, &refusal) {
				t.Errorf("want a refusal, got %v", err)
			}
			if got := len(codeBreakerView(state).Guesses); got != before {
				t.Errorf("want %d guesses, got %d", before, got)
			}
		})
	}
}

func TestAStoredCodeBreakerReadsBackAsItWas(t *testing.T) {
	state := knownCode(0, 1, 2, 3).Begin([]int{0})
	guess(t, state, 0, 2, 4, 4)

	stored, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := games.CodeBreakerRules{}.Load(stored)
	if err != nil {
		t.Fatal(err)
	}

	if got, want := loaded.View(0), state.View(0); !reflect.DeepEqual(got, want) {
		t.Errorf("view = %+v, want %+v", got, want)
	}
	guess(t, loaded, 0, 1, 2, 3)
	if loaded.Results() == nil {
		t.Error("want the same secret after loading")
	}
}
