// Package roomplayers lets a Player take a place in a Room, and give it up.
package roomplayers

import (
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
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

// Destroy takes a Player out of the Room: themselves, which is leaving, or, for the
// Host, someone else, who then stays out.
func Destroy(r *web.Request) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return turnedAway(err)
	}

	place, err := model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).FromRoute(r, "player")
	if err != nil {
		return web.Fail(err)
	}

	player := actions.CurrentPlayer(r)
	if player.Is(place) {
		if err := actions.LeaveRoom(r, room, player); err != nil {
			return web.Fail(err)
		}

		return web.RedirectRoute("home")
	}

	if err := actions.RemoveFromRoom(r, room, player, place.ID); err != nil {
		return turnedAway(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}

func turnedAway(err error) *web.Response {
	refusal, ok := errors.AsType[actions.Refusal](err)
	switch {
	case !ok:
		return web.Fail(err)
	case refusal == actions.HostRemoves:
		return web.Abort(http.StatusForbidden)
	case refusal == actions.NicknameInRoom:
		return web.Invalid("nickname", refusal.Error())
	default:
		return web.RedirectRoute("home").WithError("code", refusal.Error())
	}
}
