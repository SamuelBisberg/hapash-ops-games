package games

import (
	"encoding/json/v2"
	"fmt"
	"math/rand/v2"
	"slices"
)

const memoryPairs = 8

// MemoryMatchRules lay out 8 pairs of cards, which one seat turns over two at a time.
type MemoryMatchRules struct {
	// Shuffle orders the cards. Nil orders them at random.
	Shuffle func(faces []int)
}

// MemoryView is a Memory Match as its Player sees it.
type MemoryView struct {
	Cards []MemoryCard `json:"cards"`
	Moves int          `json:"moves"`
}

type MemoryCard struct {
	// Face is nil while the card is face down.
	Face    *int `json:"face"`
	Matched bool `json:"matched"`
}

type MemorySummary struct {
	Moves int `json:"moves"`
	Pairs int `json:"pairs"`
}

type memoryState struct {
	Seat    int    `json:"seat"`
	Faces   []int  `json:"faces"`
	Matched []bool `json:"matched"`
	// Open is the cards of the latest move that didn't make a pair, or its first card.
	Open  []int `json:"open"`
	Moves int   `json:"moves"`
	Left  bool  `json:"left"`
}

func (m MemoryMatchRules) Begin(seats []int) State {
	faces := make([]int, 2*memoryPairs)
	for card := range faces {
		faces[card] = card / 2
	}

	if m.Shuffle != nil {
		m.Shuffle(faces)
	} else {
		rand.Shuffle(len(faces), func(i, j int) { faces[i], faces[j] = faces[j], faces[i] })
	}

	return &memoryState{Seat: seats[0], Faces: faces, Matched: make([]bool, len(faces))}
}

func (MemoryMatchRules) Load(stored []byte) (State, error) {
	var state memoryState
	if err := json.Unmarshal(stored, &state); err != nil {
		return nil, fmt.Errorf("reading a Memory Match: %w", err)
	}

	return &state, nil
}

// Choose turns over the card at choice, counting from 0.
func (s *memoryState) Choose(seat, choice int) error {
	switch {
	case s.Results() != nil:
		return Refusal("That Match is over.")
	case seat != s.Seat:
		return Refusal("You aren't playing this Match.")
	case choice < 0 || choice >= len(s.Faces):
		return Refusal("There is no such card.")
	case s.Matched[choice] || slices.Contains(s.Open, choice):
		return Refusal("That card is already face up.")
	}

	// A pair that didn't match stays face up until now.
	if len(s.Open) == 2 {
		s.Open = nil
	}

	s.Open = append(s.Open, choice)
	if len(s.Open) < 2 {
		return nil
	}

	s.Moves++
	if first := s.Open[0]; s.Faces[first] == s.Faces[choice] {
		s.Matched[first], s.Matched[choice] = true, true
		s.Open = nil
	}

	return nil
}

// Expire does nothing, as a Single-player Game has no time limit.
func (s *memoryState) Expire(Penalty) {}

// Step is always 0, as a Single-player Game has no Turns or Rounds.
func (s *memoryState) Step() int { return 0 }

func (s *memoryState) Remove(seat int) {
	if seat == s.Seat && s.Results() == nil {
		s.Left = true
	}
}

func (s *memoryState) View(int) any {
	cards := make([]MemoryCard, len(s.Faces))
	for card, face := range s.Faces {
		cards[card].Matched = s.Matched[card]
		if s.Matched[card] || slices.Contains(s.Open, card) {
			cards[card].Face = &face
		}
	}

	return MemoryView{Cards: cards, Moves: s.Moves}
}

func (s *memoryState) Summary() any {
	return MemorySummary{Moves: s.Moves, Pairs: s.pairs()}
}

func (s *memoryState) Results() []Result {
	switch {
	case s.Left:
		return []Result{{Seat: s.Seat, Score: s.Moves, Outcome: Lost}}
	case s.pairs() == memoryPairs:
		return []Result{{Seat: s.Seat, Score: s.Moves, Outcome: Won}}
	default:
		return nil
	}
}

func (s *memoryState) pairs() int {
	matched := 0
	for _, is := range s.Matched {
		if is {
			matched++
		}
	}

	return matched / 2
}
