package models

import (
	"time"

	"github.com/spatie/laravel-medialibrary-go"

	"app/support/games"
)

// GamePicture is the media collection that holds a Game's one picture.
const GamePicture = "picture"

// Game is what the Hub shows of a Game. Its rules are in the code catalog, under the
// same GameID, which a Game that is only announced needn't be in.
type Game struct {
	ID          int64         `json:"-"`
	GameID      games.ID      `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Section     games.Section `json:"section"`
	MinPlayers  int           `json:"min_players"`
	MaxPlayers  int           `json:"max_players"`
	// Minutes is how long a Match lasts, or 0 while that isn't known.
	Minutes         int        `json:"minutes"`
	RequiresSockets bool       `json:"requires_sockets"`
	Playable        bool       `json:"playable"`
	TimesPlayed     int        `json:"-"`
	LastPlayedAt    *time.Time `json:"-"`
	CreatedAt       time.Time  `json:"-"`
	UpdatedAt       time.Time  `json:"-"`

	Media []medialibrary.Media `json:"-" model:"morph_many,name=owner"`
}

func (Game) MorphName() string {
	return "game"
}
