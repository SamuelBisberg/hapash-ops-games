package games

// Penalty is what running out of time costs a Player.
type Penalty string

const (
	// LosePenalty puts the Player out of the Match.
	LosePenalty Penalty = "lose"
	// NoPenalty costs the Player only the choice they didn't make.
	NoPenalty Penalty = "none"
)

// TimeLimits are the seconds a Host may give each Turn or Round.
var TimeLimits = []int{15, 30, 60}

const DefaultTimeLimit = 30

// Rules are how one Game is played. They know nothing of requests, the database or screens.
type Rules interface {
	// Begin starts a Match between the seats.
	Begin(seats []int) State
	// Load reads back a State that was stored.
	Load(stored []byte) (State, error)
}

// State is where a Match is at. It is stored as its JSON encoding, which no browser is
// ever sent: a browser gets a View. Players are known to it by their seat only.
type State interface {
	// Choose applies a seat's choice, or returns a [Refusal] and changes nothing.
	Choose(seat, choice int) error
	// Expire ends the Turn or Round whose time has run out, charging the penalty to
	// whoever didn't choose. It does nothing once the Match is over.
	Expire(penalty Penalty)
	// Step counts the Turns or Rounds that have ended, so that each new one can be given
	// the full time limit.
	Step() int
	// Remove takes a seat out of the Match. It does nothing to a seat that is out already.
	Remove(seat int)
	// View is what the seat may see.
	View(seat int) any
	// Summary is what anyone may see, such as in a list of the running Matches.
	Summary() Summary
	// Results is nil until the Match is over.
	Results() []Result
}

// Summary is how a running Match stands, as far as anyone may know.
type Summary struct {
	// Progress is how far the Match has got, in words, such as "Round 2 of 5".
	Progress string
	// RoomWins is true for a Game whose Matches keep no score of their own, so that
	// what is shown is how often each seat has won at it in the Room.
	RoomWins bool
	// Leaders are the seats ahead in the Match, which have Points each.
	Leaders []int
	Points  int
}

type Outcome string

const (
	Won  Outcome = "won"
	Lost Outcome = "lost"
	Draw Outcome = "draw"
)

type Result struct {
	Seat    int
	Score   int
	Outcome Outcome
}

// Refusal is why a choice isn't allowed, in words for the Player who made it.
type Refusal string

func (r Refusal) Error() string {
	return string(r)
}
