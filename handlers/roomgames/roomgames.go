// Package roomgames is the Game of a Room's next Match.
package roomgames

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
	"app/support/games"
)

type RoomGame struct {
	Game games.ID `json:"game"`
}

func (f *RoomGame) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Game, rule.Required))
}

func Update(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	form, err := r.Validate[RoomGame]()
	if err != nil {
		return web.Fail(err)
	}

	game, err := actions.RoomGame(r, form.Game)
	if err == nil {
		err = actions.SwitchGame(r, room, actions.CurrentPlayer(r), game)
	}
	return rooms.Answer(room, "game", err)
}
