// Package roomlisting is whether a Room is on the Hub's Live Now list.
package roomlisting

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

func set(r *web.Request, listed bool) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	err = actions.SetListed(r, room, actions.CurrentPlayer(r), listed)
	return rooms.Answer(room, "listing", err)
}
