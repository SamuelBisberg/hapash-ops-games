// Package roompicks is the Host's choice of who plays a Room's next Match.
package roompicks

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
	"app/models"
)

type RoomPicks struct {
	// Players are the IDs of the places of everyone who is to play, which may be none.
	Players []int64 `json:"players"`
}

func (f *RoomPicks) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Players, rule.Max(models.RoomCapacity)))
}

func Update(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	form, err := r.Validate[RoomPicks]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.PickPlayers(r, room, actions.CurrentPlayer(r), form.Players)
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("pick", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}
