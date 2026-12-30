package events

import (
	"strconv"

	"go.laravel.com/broadcast"
)

// HubChannel is where the Hub listens.
const HubChannel = "hub"

// RoomChannel is where the screens of the Room with this ID listen.
func RoomChannel(id int64) string {
	return "rooms." + strconv.FormatInt(id, 10)
}

// Updated tells browsers that what they show has changed, and nothing more: each then
// fetches its own view. Anyone at all may listen, so it carries nothing.
type Updated struct {
	// Room is the ID of the Room whose screens have changed, or 0 for none.
	Room int64 `json:"-"`
	// Hub is true when the Hub's screen may have changed.
	Hub bool `json:"-"`
}

func (e Updated) BroadcastOn() []broadcast.Channel {
	var channels []broadcast.Channel
	if e.Room != 0 {
		channels = append(channels, broadcast.Public(RoomChannel(e.Room)))
	}
	if e.Hub {
		channels = append(channels, broadcast.Public(HubChannel))
	}

	return channels
}

// BroadcastNow publishes without the queue, so that no worker is needed.
func (Updated) BroadcastNow() bool {
	return true
}

// BroadcastVia leaves SOCKETS_ENABLED alone to decide, whatever BROADCAST_CONNECTION is.
func (Updated) BroadcastVia() string {
	return "reverb"
}
