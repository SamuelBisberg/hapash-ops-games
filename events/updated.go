package events

import (
	"strconv"

	"go.laravel.com/broadcast"

	"app/support/sockets"
)

const HubChannel = "hub"

func RoomChannel(id int64) string {
	return "rooms." + strconv.FormatInt(id, 10)
}

// Updated tells browsers that what they show has changed, and nothing more: each then
// fetches its own view. Anyone at all may listen, so it carries nothing.
type Updated struct {
	// Room is the ID of the Room whose screens have changed, or 0 for none.
	Room int64 `json:"-"`
	Hub  bool  `json:"-"`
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

// BroadcastVia leaves LIVE_UPDATES alone to decide, whatever BROADCAST_CONNECTION is.
func (Updated) BroadcastVia() string {
	return sockets.Connection
}
