package games

import (
	"encoding/json/v2"
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	// CodeLength is how many pegs a code has, each one of CodeColours.
	CodeLength  = 4
	CodeColours = 6
	CodeGuesses = 10
)

// codes is how many different codes there are.
const codes = CodeColours * CodeColours * CodeColours * CodeColours

// CodeBreakerRules hide a code of coloured pegs, which one seat has to guess.
type CodeBreakerRules struct {
	// Draw picks the code. Nil picks one at random.
	Draw func() [CodeLength]int
}

// CodeBreakerView is a Code Breaker Match as its Player sees it.
type CodeBreakerView struct {
	Guesses []CodeBreakerGuess `json:"guesses"`
	// Code is nil until the Match is over.
	Code    *[CodeLength]int `json:"code"`
	Limit   int              `json:"limit"`
	Colours int              `json:"colours"`
}

// CodeBreakerGuess is a guess and its clue.
type CodeBreakerGuess struct {
	Pegs [CodeLength]int `json:"pegs"`
	// Exact counts the pegs of the right colour in the right place, and Partial the
	// other pegs of a colour the code has elsewhere.
	Exact   int `json:"exact"`
	Partial int `json:"partial"`
}

type codeBreakerState struct {
	Seat    int                `json:"seat"`
	Code    [CodeLength]int    `json:"code"`
	Guesses []CodeBreakerGuess `json:"guesses"`
	Left    bool               `json:"left"`
}

// CodeBreakerChoice is the choice that guesses pegs, each a colour counting from 0.
func CodeBreakerChoice(pegs [CodeLength]int) int {
	choice := 0
	for _, colour := range slices.Backward(pegs[:]) {
		choice = choice*CodeColours + colour
	}

	return choice
}

func (r CodeBreakerRules) Begin(seats []int) State {
	draw := r.Draw
	if draw == nil {
		draw = drawCode
	}

	return &codeBreakerState{Seat: seats[0], Code: draw(), Guesses: []CodeBreakerGuess{}}
}

func drawCode() (code [CodeLength]int) {
	for peg := range code {
		code[peg] = rand.IntN(CodeColours)
	}

	return code
}

func (CodeBreakerRules) Load(stored []byte) (State, error) {
	var state codeBreakerState
	if err := json.Unmarshal(stored, &state); err != nil {
		return nil, fmt.Errorf("reading a Code Breaker: %w", err)
	}

	return &state, nil
}

// Choose guesses the pegs that choice stands for, as [CodeBreakerChoice] has it.
func (s *codeBreakerState) Choose(seat, choice int) error {
	switch {
	case s.Results() != nil:
		return Refusal("That Match is over.")
	case seat != s.Seat:
		return Refusal("You aren't playing this Match.")
	case choice < 0 || choice >= codes:
		return Refusal("There is no such guess.")
	}

	var pegs [CodeLength]int
	for peg := range pegs {
		pegs[peg], choice = choice%CodeColours, choice/CodeColours
	}
	s.Guesses = append(s.Guesses, s.clue(pegs))

	return nil
}

func (s *codeBreakerState) clue(pegs [CodeLength]int) CodeBreakerGuess {
	guess := CodeBreakerGuess{Pegs: pegs}

	// The pegs that aren't exact, counted by colour.
	var hidden, guessed [CodeColours]int
	for peg, colour := range pegs {
		if colour == s.Code[peg] {
			guess.Exact++
			continue
		}
		hidden[s.Code[peg]]++
		guessed[colour]++
	}
	for colour := range hidden {
		guess.Partial += min(hidden[colour], guessed[colour])
	}

	return guess
}

// Expire does nothing, as a Single-player Game has no time limit.
func (s *codeBreakerState) Expire(Penalty) {}

// Step is always 0, as a Single-player Game has no Turns or Rounds.
func (s *codeBreakerState) Step() int { return 0 }

func (s *codeBreakerState) Remove(seat int) {
	if seat == s.Seat && s.Results() == nil {
		s.Left = true
	}
}

func (s *codeBreakerState) View(int) any {
	view := CodeBreakerView{Guesses: s.Guesses, Limit: CodeGuesses, Colours: CodeColours}
	if s.Results() != nil {
		view.Code = &s.Code
	}

	return view
}

func (s *codeBreakerState) Summary() Summary {
	return Summary{Progress: fmt.Sprintf("%d of %d guesses used", len(s.Guesses), CodeGuesses)}
}

func (s *codeBreakerState) Results() []Result {
	used := len(s.Guesses)
	switch {
	case used > 0 && s.Guesses[used-1].Exact == CodeLength:
		return []Result{{Seat: s.Seat, Score: used, Outcome: Won}}
	case s.Left || used == CodeGuesses:
		return []Result{{Seat: s.Seat, Score: used, Outcome: Lost}}
	default:
		return nil
	}
}
