// Package roomplayers lets a Player take a place in a Room.
package roomplayers

import (
	"errors"

	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/rules"
	"app/support/guest"
)

type NewRoomPlayer struct {
	// Nickname is what a Guest asks to be called. An Account uses its own.
	Nickname string `json:"nickname"`
}

func (f *NewRoomPlayer) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rules.GuestNickname(r, &f.Nickname)), nil
}

func Store(r *web.Request) *web.Response {
	room, member, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return turnedAway(err)
	}
	if member {
		return web.RedirectRoute("rooms.show", room.Code)
	}

	form, err := r.Validate[NewRoomPlayer]()
	if err != nil {
		return web.Fail(err)
	}

	player := actions.CurrentPlayer(r)
	if player.UserID == nil {
		player.Nickname = form.Nickname
	}

	if err := actions.JoinRoom(r, room, player); err != nil {
		return turnedAway(err)
	}
	if player.UserID == nil {
		guest.RememberNickname(r, player.Nickname)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}

func turnedAway(err error) *web.Response {
	refusal, ok := errors.AsType[actions.Refusal](err)
	switch {
	case !ok:
		return web.Fail(err)
	case refusal == actions.NicknameInRoom:
		return web.Invalid("nickname", refusal.Error())
	default:
		return web.RedirectRoute("home").WithError("code", refusal.Error())
	}
}
