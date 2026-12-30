// Package roomentries takes a Player from a typed code to its Room.
package roomentries

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/rules"
)

type NewRoomEntry struct {
	Code string `json:"code"`
}

func (f *NewRoomEntry) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required).Label("Room code"))
}

// Store puts a Player with a Nickname straight into the Room, and asks anyone else for one.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewRoomEntry]()
	if err != nil {
		return web.Fail(err)
	}

	room, member, err := actions.FindRoom(r, form.Code)
	if err != nil {
		return turnedAway(err)
	}

	show := web.RedirectRoute("rooms.show", room.Code)
	player := actions.CurrentPlayer(r)
	if member || player.Nickname == "" {
		return show
	}

	// An Account may have taken a Guest's Nickname since they last used it.
	if player.UserID == nil {
		failed, err := validation.Validate(r, &player, rules.Nickname(&player.Nickname, nil))
		if err != nil {
			return web.Fail(err)
		}
		if len(failed) > 0 {
			return show.WithErrors(&web.InputError{Fields: failed})
		}
	}

	err = actions.JoinRoom(r, room, player)
	if errors.Is(err, actions.NicknameInRoom) {
		return show.WithError("nickname", actions.NicknameInRoom.Error())
	}
	if err != nil {
		return turnedAway(err)
	}

	return show
}

func turnedAway(err error) *web.Response {
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return web.Invalid("code", refusal.Error())
	}

	return web.Fail(err)
}
