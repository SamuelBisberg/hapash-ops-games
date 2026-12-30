package games

import (
	"encoding/json/v2"
	"fmt"
	"slices"
)

const (
	lowestUniqueRounds  = 5
	lowestUniqueHighest = 30
)

// LowestUniqueNumberRules have every seat pick a number in secret, Round after Round.
// The lowest number that only one seat picked scores a point. A seat that is put out
// takes no more part, and the last seat in wins.
type LowestUniqueNumberRules struct{}

// LowestUniqueNumberView is a Lowest Unique Number Match as one seat sees it.
type LowestUniqueNumberView struct {
	// Round is the Round being played, counted from 1, or the last once all are over.
	Round  int `json:"round"`
	Rounds int `json:"rounds"`
	// Highest is the largest number that can be picked, the smallest being 1.
	Highest int `json:"highest"`
	// Pick is what this seat picked in the open Round, or nil.
	Pick  *int                     `json:"pick"`
	Seats []LowestUniqueNumberSeat `json:"seats"`
	// History is the Rounds that have ended, the first of them first.
	History []LowestUniqueNumberRound `json:"history"`
}

type LowestUniqueNumberSeat struct {
	Seat  int `json:"seat"`
	Score int `json:"score"`
	// Picked is true once the seat has picked in the open Round, whatever the number.
	Picked bool `json:"picked"`
	Out    bool `json:"out"`
}

type LowestUniqueNumberRound struct {
	// Picks is the number each seat picked, leaving out those who didn't.
	Picks map[int]int `json:"picks"`
	// Winner is the seat that scored, or nil if every number was picked more than once.
	Winner *int `json:"winner"`
}

// LowestUniqueNumberSummary is the Round being played and who is ahead.
type LowestUniqueNumberSummary struct {
	Round  int `json:"round"`
	Rounds int `json:"rounds"`
	// Leaders are the seats in the Match with the most Points, or none while nobody has scored.
	Leaders []int `json:"leaders"`
	Points  int   `json:"points"`
}

type lowestUniqueState struct {
	Seats   []lowestUniqueSeat        `json:"seats"`
	History []LowestUniqueNumberRound `json:"history"`
}

type lowestUniqueSeat struct {
	Seat  int `json:"seat"`
	Score int `json:"score"`
	// Pick is the number picked in the open Round, or nil.
	Pick *int `json:"pick"`
	Out  bool `json:"out"`
	// OutLast is true for a seat that time put out together with everyone still in.
	OutLast bool `json:"out_last"`
}

func (LowestUniqueNumberRules) Begin(seats []int) State {
	state := &lowestUniqueState{History: []LowestUniqueNumberRound{}}
	for _, seat := range seats {
		state.Seats = append(state.Seats, lowestUniqueSeat{Seat: seat})
	}

	return state
}

func (LowestUniqueNumberRules) Load(stored []byte) (State, error) {
	var state lowestUniqueState
	if err := json.Unmarshal(stored, &state); err != nil {
		return nil, fmt.Errorf("reading a Lowest Unique Number: %w", err)
	}

	return &state, nil
}

func (s *lowestUniqueState) Choose(seat, choice int) error {
	mine := s.seat(seat)
	switch {
	case s.Results() != nil:
		return Refusal("That Match is over.")
	case mine == nil:
		return Refusal("You aren't playing this Match.")
	case mine.Out:
		return Refusal("You are out of this Match.")
	case choice < 1 || choice > lowestUniqueHighest:
		return Refusal(fmt.Sprintf("Pick a number from 1 to %d.", lowestUniqueHighest))
	case mine.Pick != nil:
		return Refusal("You have already picked in this Round.")
	}

	mine.Pick = &choice
	s.endRoundIfAllPicked()

	return nil
}

func (s *lowestUniqueState) endRoundIfAllPicked() {
	if !slices.ContainsFunc(s.Seats, func(seat lowestUniqueSeat) bool { return !seat.Out && seat.Pick == nil }) {
		s.endRound()
	}
}

// endRound scores the picks of the open Round and opens the next.
func (s *lowestUniqueState) endRound() {
	round := LowestUniqueNumberRound{Picks: map[int]int{}}
	times := map[int]int{}
	for _, seat := range s.Seats {
		if seat.Pick != nil {
			round.Picks[seat.Seat] = *seat.Pick
			times[*seat.Pick]++
		}
	}

	var winner *lowestUniqueSeat
	for i := range s.Seats {
		seat := &s.Seats[i]
		if seat.Pick != nil && times[*seat.Pick] == 1 && (winner == nil || *seat.Pick < *winner.Pick) {
			winner = seat
		}
	}
	if winner != nil {
		winner.Score++
		round.Winner = new(winner.Seat)
	}

	for i := range s.Seats {
		s.Seats[i].Pick = nil
	}
	s.History = append(s.History, round)
}

// seat finds a seat of the Match, or returns nil.
func (s *lowestUniqueState) seat(seat int) *lowestUniqueSeat {
	i := slices.IndexFunc(s.Seats, func(other lowestUniqueSeat) bool { return other.Seat == seat })
	if i < 0 {
		return nil
	}

	return &s.Seats[i]
}

// Expire ends the Round with the picks that were made. With the penalty it puts out
// whoever didn't pick, and without one they only miss the Round.
func (s *lowestUniqueState) Expire(penalty Penalty) {
	if s.Results() != nil {
		return
	}

	if penalty == LosePenalty {
		everyone := !slices.ContainsFunc(s.Seats, func(seat lowestUniqueSeat) bool { return !seat.Out && seat.Pick != nil })
		for i := range s.Seats {
			if seat := &s.Seats[i]; !seat.Out && seat.Pick == nil {
				seat.Out, seat.OutLast = true, everyone
			}
		}
	}

	s.endRound()
}

func (s *lowestUniqueState) Step() int {
	return len(s.History)
}

// Remove puts the seat out, and drops its pick of the open Round.
func (s *lowestUniqueState) Remove(seat int) {
	mine := s.seat(seat)
	if mine == nil || mine.Out || s.Results() != nil {
		return
	}
	mine.Out, mine.Pick = true, nil

	// A last seat has won, so its open Round is never ended, or shown.
	if len(s.in()) > 1 {
		s.endRoundIfAllPicked()
	}
}

func (s *lowestUniqueState) View(seat int) any {
	view := LowestUniqueNumberView{
		Round:   s.round(),
		Rounds:  lowestUniqueRounds,
		Highest: lowestUniqueHighest,
		History: s.History,
	}
	if mine := s.seat(seat); mine != nil {
		view.Pick = mine.Pick
	}
	for _, seat := range s.Seats {
		view.Seats = append(view.Seats, LowestUniqueNumberSeat{
			Seat:   seat.Seat,
			Score:  seat.Score,
			Picked: seat.Pick != nil,
			Out:    seat.Out,
		})
	}

	return view
}

func (s *lowestUniqueState) round() int {
	return min(len(s.History)+1, lowestUniqueRounds)
}

func (s *lowestUniqueState) Summary() any {
	summary := LowestUniqueNumberSummary{Round: s.round(), Rounds: lowestUniqueRounds}
	summary.Leaders, summary.Points = s.leaders()

	return summary
}

// Results gives the win to the last seat in, or after the last Round to those in with
// the most points. Nobody wins a Match without points, or one that put out all who were
// left at once.
func (s *lowestUniqueState) Results() []Result {
	in := s.in()
	if len(in) > 1 && len(s.History) < lowestUniqueRounds {
		return nil
	}

	winners, _ := s.leaders()
	if len(in) == 1 {
		winners = []int{in[0].Seat}
	}

	results := make([]Result, len(s.Seats))
	for i, seat := range s.Seats {
		outcome := Lost
		switch {
		case slices.Contains(winners, seat.Seat):
			outcome = Won
		case seat.OutLast, !seat.Out && len(winners) == 0:
			outcome = Draw
		}
		results[i] = Result{Seat: seat.Seat, Score: seat.Score, Outcome: outcome}
	}

	return results
}

// in is the seats that are not out.
func (s *lowestUniqueState) in() []lowestUniqueSeat {
	return slices.DeleteFunc(slices.Clone(s.Seats), func(seat lowestUniqueSeat) bool { return seat.Out })
}

// leaders is the seats in with the most points, or none while none of them has any.
func (s *lowestUniqueState) leaders() (seats []int, points int) {
	for _, seat := range s.in() {
		if seat.Score > points {
			seats, points = nil, seat.Score
		}
		if seat.Score == points && points > 0 {
			seats = append(seats, seat.Seat)
		}
	}

	return seats, points
}
