// Package games is the catalog of the Games the Hub offers.
package games

import (
	"embed"
	"io/fs"
	"slices"
)

// ID names a Game for good. Records store it, so it is never renamed or reused.
type ID string

const (
	MemoryMatch        ID = "memory-match"
	CodeBreaker        ID = "code-breaker"
	TicTacToe          ID = "tic-tac-toe"
	LowestUniqueNumber ID = "lowest-unique-number"
	Chess              ID = "chess"
)

type Section string

const (
	SinglePlayer Section = "single-player"
	Multiplayer  Section = "multiplayer"
)

type Game struct {
	ID   ID     `json:"id"`
	Name string `json:"name"`
	// Description only seeds the games table, as [Picture] does. The table owns both from then on.
	Description string  `json:"-"`
	Section     Section `json:"section"`
	MinPlayers  int     `json:"min_players"`
	MaxPlayers  int     `json:"max_players"`
	// Minutes is how long a Match lasts, or 0 while that isn't known.
	Minutes         int  `json:"minutes"`
	RequiresSockets bool `json:"-"`
	// Playable is false for a Game that is announced but can't be opened yet.
	Playable bool `json:"playable"`
	// DefaultPenalty is what a new Room charges for running out of time.
	DefaultPenalty Penalty `json:"-"`
	// ScoreUnit is what a Single-player Match's score counts, for its result's
	// announcement, and ScorePlural its name for more than one. Both are empty to leave
	// the score out.
	ScoreUnit   string `json:"-"`
	ScorePlural string `json:"-"`
	// WinVerb and LossVerb say what a Single-player Match's Player did to the Game.
	// LossVerb is empty for a Game that announces a loss as it does a win.
	WinVerb  string `json:"-"`
	LossVerb string `json:"-"`
	// Rules is nil for a Game whose rules aren't written yet.
	Rules Rules `json:"-"`
}

// Catalog is a list of Games, in the order the Hub shows them.
type Catalog []Game

// All is every Game there is.
var All = Catalog{
	{ID: MemoryMatch, Name: "Memory Match", Description: "Turn over cards and find every pair in as few moves as you can.", Section: SinglePlayer, MinPlayers: 1, MaxPlayers: 1, Minutes: 2, Playable: true, ScoreUnit: "move", ScorePlural: "moves", WinVerb: "finished", Rules: MemoryMatchRules{}},
	{ID: CodeBreaker, Name: "Code Breaker", Description: "Crack the hidden colour code from the clues each guess leaves.", Section: SinglePlayer, MinPlayers: 1, MaxPlayers: 1, Minutes: 5, Playable: true, ScoreUnit: "guess", ScorePlural: "guesses", WinVerb: "cracked", LossVerb: "didn't crack", Rules: CodeBreakerRules{}},
	{ID: TicTacToe, Name: "Tic-Tac-Toe", Description: "Take turns marking the grid and line up three before your rival.", Section: Multiplayer, MinPlayers: 2, MaxPlayers: 2, Minutes: 1, Playable: true, DefaultPenalty: LosePenalty, Rules: TicTacToeRules{}},
	{ID: LowestUniqueNumber, Name: "Lowest Unique Number", Description: "Pick a number in secret. The lowest one nobody else picked wins.", Section: Multiplayer, MinPlayers: 3, MaxPlayers: 15, Minutes: 3, Playable: true, DefaultPenalty: NoPenalty, Rules: LowestUniqueNumberRules{}},
	{ID: Chess, Name: "Chess", Description: "The classic duel: outthink your opponent and checkmate the king.", Section: Multiplayer, MinPlayers: 2, MaxPlayers: 2},
}

// Offered leaves out the Games that require sockets while sockets are off.
func (c Catalog) Offered(sockets bool) Catalog {
	return slices.DeleteFunc(slices.Clone(c), func(g Game) bool { return g.RequiresSockets && !sockets })
}

// Find returns the Game with id.
func (c Catalog) Find(id ID) (Game, bool) {
	i := slices.IndexFunc(c, func(g Game) bool { return g.ID == id })
	if i < 0 {
		return Game{}, false
	}

	return c[i], true
}

//go:embed pictures/*.svg
var pictures embed.FS

// Picture opens the illustration of the Game with id.
func Picture(id ID) (fs.File, error) {
	return pictures.Open("pictures/" + string(id) + ".svg")
}
