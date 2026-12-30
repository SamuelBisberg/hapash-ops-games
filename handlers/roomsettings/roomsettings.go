// Package roomsettings is the time limit and penalty of a Room's Matches.
package roomsettings

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
	"app/support/games"
)

type RoomSettings struct {
	// TimeLimit is the seconds each Turn or Round gets.
	TimeLimit int           `json:"time_limit"`
	Penalty   games.Penalty `json:"penalty"`
}

func (f *RoomSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.TimeLimit, rule.Required, rule.In(games.TimeLimits...)).Label("time limit"),
		rule.Field(&f.Penalty, rule.Required, rule.In(games.LosePenalty, games.NoPenalty)),
	)
}

func Update(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	form, err := r.Validate[RoomSettings]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ChangeSettings(r, room, actions.CurrentPlayer(r), form.TimeLimit, form.Penalty)
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("settings", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}
