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
	HostID    *int64     `json:"host_id"`
	ClosedAt  *time.Time `json:"closed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type RoomPlayerStatus string

const RoomMember RoomPlayerStatus = "member"

// RoomPlayer is one Player's place in one Room.
type RoomPlayer struct {
	ID        int64            `json:"id"`
	RoomID    int64            `json:"room_id"`
	UserID    *int64           `json:"-"`
	GuestKey  *string          `json:"-"`
	Nickname  string           `json:"nickname"`
	Status    RoomPlayerStatus `json:"status"`
	Ready     bool             `json:"ready"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}
