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
	Summary() any
	// Results is nil until the Match is over.
	Results() []Result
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
