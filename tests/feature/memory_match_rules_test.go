package feature_test

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"

	"app/support/games"
)

var unshuffled = games.MemoryMatchRules{Shuffle: func([]int) {}}

func choose(t *testing.T, state games.State, cards ...int) {
	t.Helper()

	for _, card := range cards {
		if err := state.Choose(0, card); err != nil {
			t.Fatalf("flipping card %d: %v", card, err)
		}
	}
}

func TestMemoryMatchRulesDealEightPairsAtRandom(t *testing.T) {
	deals := map[[16]int]bool{}

	for range 5 {
		state := games.MemoryMatchRules{}.Begin([]int{0})

		// Each card is read right after it is turned over, while it is surely face up.
		var faces [16]int
		for card := range 16 {
			choose(t, state, card)
			faces[card] = *state.View(0).(games.MemoryView).Cards[card].Face
		}

		times := map[int]int{}
		for _, face := range faces {
			times[face]++
		}
		if len(times) != 8 {
			t.Fatalf("want 8 pairs, got %v", faces)
		}
		for face, count := range times {
			if count != 2 {
				t.Fatalf("want two of face %d, got %v", face, faces)
			}
		}
		deals[faces] = true
	}

	if len(deals) == 1 {
		t.Error("want the cards shuffled, got the same deal every time")
	}
}

func TestMemoryMatchRulesWinWithEveryPairFoundAndScoreTheMoves(t *testing.T) {
	state := unshuffled.Begin([]int{0})
	choose(t, state, 0, 2)
	choose(t, state, 1, 0)

	if got := state.Summary(); got != (games.MemorySummary{Moves: 2, Pairs: 1}) {
		t.Errorf("summary = %+v", got)
	}
	if got := state.Results(); got != nil {
		t.Errorf("want no results yet, got %+v", got)
	}

	choose(t, state, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15)

	want := []games.Result{{Seat: 0, Score: 9, Outcome: games.Won}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
}

func TestMemoryMatchRulesAreLostByTheSeatThatIsRemoved(t *testing.T) {
	state := unshuffled.Begin([]int{0})
	choose(t, state, 0, 1)

	state.Remove(0)

	want := []games.Result{{Seat: 0, Score: 1, Outcome: games.Lost}}
	if got := state.Results(); !reflect.DeepEqual(got, want) {
		t.Errorf("results = %+v, want %+v", got, want)
	}
	if err := state.Choose(0, 2); !errors.Is(err, games.Refusal("That Match is over.")) {
		t.Errorf("flipping after removal = %v", err)
	}
}

func TestMemoryMatchRulesHaveNoTimeLimit(t *testing.T) {
	state := unshuffled.Begin([]int{0})
	choose(t, state, 0)

	state.Expire(games.NoPenalty)

	if got := state.Results(); got != nil {
		t.Errorf("want the Match to go on, got %+v", got)
	}
	choose(t, state, 1)
}

func TestMemoryMatchRulesRefuseAnotherSeat(t *testing.T) {
	state := unshuffled.Begin([]int{0})

	if err := state.Choose(1, 0); !errors.Is(err, games.Refusal("You aren't playing this Match.")) {
		t.Errorf("flipping from another seat = %v", err)
	}
}

func TestAStoredMemoryMatchReadsBackAsItWas(t *testing.T) {
	state := unshuffled.Begin([]int{0})
	choose(t, state, 0, 1, 2)

	stored, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := unshuffled.Load(stored)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(loaded.View(0), state.View(0)) {
		t.Errorf("view = %+v, want %+v", loaded.View(0), state.View(0))
	}
}
