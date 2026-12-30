package models

import (
	"time"

	"app/support/games"
)

// RoomCapacity is how many Players a Room holds, whatever its Game.
const RoomCapacity = 15

type Room struct {
	ID     int64    `json:"id"`
	Code   string   `json:"code"`
	GameID games.ID `json:"game_id"`
	// HostID is the ID of a RoomPlayer.
	HostID *int64 `json:"host_id"`
	// TimeLimit is the seconds each Turn or Round gets, and Penalty what running out costs.
	TimeLimit int           `json:"time_limit"`
	Penalty   games.Penalty `json:"penalty"`
	// LastActivityAt is when a Player last did something, which a check-in isn't.
	LastActivityAt time.Time  `json:"last_activity_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	// Hidden keeps the Room off the Live Now list, at its Host's wish.
	Hidden bool `json:"hidden" db:",default"`
	// PicksOpen is true while the Host's pick of who plays is short of what the Game takes.
	PicksOpen bool      `json:"picks_open" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HostedBy reports whether seated is the Host's place.
func (r Room) HostedBy(seated RoomPlayer) bool {
	return r.HostID != nil && *r.HostID == seated.ID
}

type RoomPlayerStatus string

const (
	RoomMember RoomPlayerStatus = "member"
	RoomLeft   RoomPlayerStatus = "left"
	// RoomRequested is a Player waiting for the Host to answer their Join Request.
	RoomRequested RoomPlayerStatus = "requested"
	RoomDeclined  RoomPlayerStatus = "declined"
	// RoomLapsed is a requester whom nobody was left in the Room to answer.
	RoomLapsed RoomPlayerStatus = "lapsed"
	// RoomRemoved is a Player the Host has put out for good.
	RoomRemoved RoomPlayerStatus = "removed"
)

// RoomPlayer is one Player's place in one Room.
type RoomPlayer struct {
	ID       int64            `json:"id"`
	RoomID   int64            `json:"room_id"`
	UserID   *int64           `json:"-"`
	GuestKey *string          `json:"-"`
	Nickname string           `json:"nickname"`
	Status   RoomPlayerStatus `json:"status"`
	Ready    bool             `json:"ready" db:",default"`
	// Picked is true for those the Host picked to play the next Match.
	Picked   bool      `json:"-" db:",default"`
	JoinedAt time.Time `json:"joined_at"`
	// LastSeenAt is when their browser last checked in.
	LastSeenAt time.Time `json:"last_seen_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (p RoomPlayer) Identity() Identity {
	return Identity{UserID: p.UserID, GuestKey: p.GuestKey}
}
