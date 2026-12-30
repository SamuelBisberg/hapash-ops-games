package models

import (
	"encoding/json/jsontext"
	"time"

	"go.laravel.com/db"

	"app/support/games"
)

type MatchStatus string

const (
	MatchPlaying   MatchStatus = "playing"
	MatchFinished  MatchStatus = "finished"
	MatchAbandoned MatchStatus = "abandoned"
)

// Match is one play of a Game from start to result.
type Match struct {
	ID int64 `json:"id"`
	// RoomID is nil for a Single-player Match.
	RoomID *int64   `json:"room_id"`
	GameID games.ID `json:"game_id"`
	// State holds what Players may not see, so it never goes to a browser.
	State  db.JSON[jsontext.Value] `json:"-"`
	Status MatchStatus             `json:"status"`
	// Hidden keeps the result from ever being announced, as the Room was hidden when the
	// Match ended.
	Hidden bool `json:"hidden" db:",default"`
	// TimeLimit is in seconds. It, Penalty and Deadline are nil for a Single-player Match,
	// and Deadline once the Match is over.
	TimeLimit *int           `json:"time_limit"`
	Penalty   *games.Penalty `json:"penalty"`
	Deadline  *time.Time     `json:"deadline"`
	StartedAt time.Time      `json:"started_at"`
	EndedAt   *time.Time     `json:"ended_at"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`

	Players []MatchPlayer `json:"players,omitzero" model:"has_many"`
}

// MatchPlayer is a Player's place in a Match. Only one of UserID and GuestKey is set.
type MatchPlayer struct {
	ID       int64   `json:"id"`
	MatchID  int64   `json:"match_id"`
	UserID   *int64  `json:"user_id"`
	GuestKey *string `json:"-"`
	// Nickname is the one they had at the time, or nil for a Guest without one.
	Nickname  *string        `json:"nickname"`
	Seat      int            `json:"seat"`
	Score     *int           `json:"score"`
	Outcome   *games.Outcome `json:"outcome"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

func (p MatchPlayer) Identity() Identity {
	return Identity{UserID: p.UserID, GuestKey: p.GuestKey}
}
