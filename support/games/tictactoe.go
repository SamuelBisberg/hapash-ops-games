package games

import (
	"encoding/json/v2"
	"fmt"
	"slices"
)

// The lines of three squares that win, the squares counted from 0 along the rows.
var ticTacToeLines = [][]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
	{0, 4, 8}, {2, 4, 6},
}

// Turns in a row without a choice that end a Match, so that it can't run for ever.
const ticTacToePasses = 3

// TicTacToeRules have two seats take squares in Turns, the first seat first.
type TicTacToeRules struct{}

// TicTacToeView is a Tic-Tac-Toe Match, which everyone sees alike.
type TicTacToeView struct {
	// Squares holds the seat that took each square, or nil.
	Squares [9]*int `json:"squares"`
	// Turn is the seat to choose next, or nil once the Match is over.
	Turn *int `json:"turn"`
	// Line is the three squares that won, if any did.
	Line []int `json:"line"`
}

type TicTacToeSummary struct {
	// Filled is how many squares are taken.
	Filled int `json:"filled"`
}

type ticTacToeState struct {
	Seats   [2]int  `json:"seats"`
	Squares [9]*int `json:"squares"`
	Turn    int     `json:"turn"`
	// Removed is the seat that was taken out of the Match, which loses it.
	Removed *int `json:"removed"`
	// Ended is how many Turns are over, and Passed how many of the latest had no choice.
	Ended  int `json:"ended"`
	Passed int `json:"passed"`
}

func (TicTacToeRules) Begin(seats []int) State {
	return &ticTacToeState{Seats: [2]int{seats[0], seats[1]}, Turn: seats[0]}
}

func (TicTacToeRules) Load(stored []byte) (State, error) {
	var state ticTacToeState
	if err := json.Unmarshal(stored, &state); err != nil {
		return nil, fmt.Errorf("reading a Tic-Tac-Toe Match: %w", err)
	}

	return &state, nil
}

// Choose takes the square at choice, counting from 0.
func (s *ticTacToeState) Choose(seat, choice int) error {
	switch {
	case s.Results() != nil:
		return Refusal("That Match is over.")
	case !slices.Contains(s.Seats[:], seat):
		return Refusal("You aren't playing this Match.")
	case seat != s.Turn:
		return Refusal("It isn't your Turn.")
	case choice < 0 || choice >= len(s.Squares):
		return Refusal("There is no such square.")
	case s.Squares[choice] != nil:
		return Refusal("That square is already taken.")
	}

	s.Squares[choice] = &seat
	s.Passed = 0
	s.endTurn()

	return nil
}

// Expire loses the Match for the seat whose Turn it is, or without a penalty passes the Turn.
func (s *ticTacToeState) Expire(penalty Penalty) {
	switch {
	case s.Results() != nil:
	case penalty == LosePenalty:
		s.Remove(s.Turn)
		s.Ended++
	default:
		s.Passed++
		s.endTurn()
	}
}

func (s *ticTacToeState) Step() int {
	return s.Ended
}

func (s *ticTacToeState) endTurn() {
	s.Ended++
	s.Turn = s.opponent(s.Turn)
}

func (s *ticTacToeState) Remove(seat int) {
	if slices.Contains(s.Seats[:], seat) && s.Results() == nil {
		s.Removed = &seat
	}
}

func (s *ticTacToeState) View(int) any {
	view := TicTacToeView{Squares: s.Squares, Line: s.line()}
	if s.Results() == nil {
		view.Turn = &s.Turn
	}

	return view
}

func (s *ticTacToeState) Summary() any {
	return TicTacToeSummary{Filled: s.filled()}
}

func (s *ticTacToeState) Results() []Result {
	switch line := s.line(); {
	case s.Removed != nil:
		return s.wonBy(s.opponent(*s.Removed))
	case line != nil:
		return s.wonBy(*s.Squares[line[0]])
	case s.filled() == len(s.Squares), s.Passed == ticTacToePasses:
		return []Result{{Seat: s.Seats[0], Outcome: Draw}, {Seat: s.Seats[1], Outcome: Draw}}
	default:
		return nil
	}
}

func (s *ticTacToeState) wonBy(winner int) []Result {
	results := make([]Result, len(s.Seats))
	for i, seat := range s.Seats {
		results[i] = Result{Seat: seat, Outcome: Lost}
		if seat == winner {
			results[i].Score, results[i].Outcome = 1, Won
		}
	}

	return results
}

// line is the first line one seat has all of, or nil.
func (s *ticTacToeState) line() []int {
	for _, line := range ticTacToeLines {
		a, b, c := s.Squares[line[0]], s.Squares[line[1]], s.Squares[line[2]]
		if a != nil && b != nil && c != nil && *a == *b && *b == *c {
			return line
		}
	}

	return nil
}

func (s *ticTacToeState) opponent(seat int) int {
	if seat == s.Seats[0] {
		return s.Seats[1]
	}

	return s.Seats[0]
}

func (s *ticTacToeState) filled() int {
	filled := 0
	for _, seat := range s.Squares {
		if seat != nil {
			filled++
		}
	}

	return filled
}
