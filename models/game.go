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
	GameID      games.ID      `json:"id" search:"filterable"`
	Name        string        `json:"name" search:"text"`
	Description string        `json:"description" search:"text"`
	Section     games.Section `json:"section" search:"filterable"`
	MinPlayers  int           `json:"min_players" search:"filterable"`
	MaxPlayers  int           `json:"max_players" search:"filterable"`
	// Minutes is how long a Match lasts, or 0 while that isn't known.
	Minutes         int        `json:"minutes" search:"filterable"`
	RequiresSockets bool       `json:"requires_sockets" search:"filterable"`
	Playable        bool       `json:"playable" search:"sortable"`
	TimesPlayed     int        `json:"times_played" search:"sortable"`
	LastPlayedAt    *time.Time `json:"-" search:"sortable"`
	// EverPlayed is computed by the database from LastPlayedAt.
	EverPlayed bool      `json:"-" db:",default" search:"sortable"`
	CreatedAt  time.Time `json:"-" search:"sortable"`
	UpdatedAt  time.Time `json:"-"`

	Media []medialibrary.Media `json:"-" model:"morph_many,name=owner"`
}

func (Game) MorphName() string {
	return "game"
}
