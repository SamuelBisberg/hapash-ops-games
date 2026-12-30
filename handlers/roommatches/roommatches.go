// Package roommatches is the Matches played in a Room.
package roommatches

import (
	"errors"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
)

// Store starts a Match.
func Store(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	err = actions.StartRoomMatch(r, room, actions.CurrentPlayer(r))
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("start", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}
