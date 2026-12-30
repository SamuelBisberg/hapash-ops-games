// Package roomready is whether a Player in a Room is ready for the next Match.
package roomready

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
)

func Store(r *web.Request) *web.Response {
	return set(r, true)
}

func Destroy(r *web.Request) *web.Response {
	return set(r, false)
}

func set(r *web.Request, ready bool) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	err = actions.SetReady(r, room, actions.CurrentPlayer(r), ready)
	return rooms.Answer(room, "ready", err)
}
