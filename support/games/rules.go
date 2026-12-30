package games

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
	// Expire applies a time limit that has run out.
	Expire()
	// Remove takes a seat out of the Match.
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
