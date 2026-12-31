// Package roommatches is the Matches played in a Room.
package roommatches

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
)

func Store(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	err = actions.StartRoomMatch(r, room, actions.CurrentPlayer(r))
	return rooms.Answer(room, "start", err)
}

func Destroy(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	err = actions.EndRoomMatch(r, room, actions.CurrentPlayer(r))
	return rooms.Answer(room, "end", err)
}
