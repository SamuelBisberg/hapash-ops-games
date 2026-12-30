// Package roomchoices is what Players choose in a Room's Match.
package roomchoices

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
	"app/support/games"
)

type NewChoice struct {
	// Choice is one number, whose meaning is up to the Game. It is a pointer, to tell
	// zero from none.
	Choice *int `json:"choice"`
	// Step is the Turn or Round the choice was made in. One that is over refuses it.
	Step *int `json:"step"`
}

func (f *NewChoice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Choice, rule.Required))
}

func Store(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	form, err := r.Validate[NewChoice]()
	if err != nil {
		return web.Fail(err)
	}

	err = actions.ChooseInRoom(r, room, actions.CurrentPlayer(r), *form.Choice, form.Step)
	if refusal, ok := errors.AsType[games.Refusal](err); ok {
		return web.Invalid("choice", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}
