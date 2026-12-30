// Package livejoinrequests is a Join Request made from the Hub's Live Now list. It goes by
// the Room's ID, as its Player isn't to learn the code before the Host lets them in.
package livejoinrequests

import (
	"errors"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	"app/rules"
	"app/services"
	"app/support/guest"
)

const (
	declined = "The Host declined your request to join."
	lapsed   = "Everyone left that Room before the Host answered you."
)

type NewJoinRequest struct {
	// Nickname is what a Guest asks to be called. An Account uses its own.
	Nickname string `json:"nickname"`
}

func (f *NewJoinRequest) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f, rules.GuestNickname(r, &f.Nickname)), nil
}

func Store(r *web.Request) *web.Response {
	room, err := model.Query[models.Room]().FromRoute(r, "room")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewJoinRequest]()
	if err != nil {
		return web.Fail(err)
	}

	player := actions.CurrentPlayer(r)
	if player.UserID == nil {
		player.Nickname = form.Nickname
	}

	err = actions.AskFromList(r, room, player)
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		if refusal == actions.NicknameInRoom {
			return web.Invalid("nickname", refusal.Error())
		}

		return web.Invalid("live", refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}
	if player.UserID == nil {
		guest.RememberNickname(r, player.Nickname)
	}

	return web.RedirectRoute("live.join-request", room.ID)
}

// Show is the wait for the Host's answer, and leads on from it once there is one.
func Show(r *web.Request) *web.Response {
	room, err := model.Query[models.Room]().FromRoute(r, "room")
	if err != nil {
		return web.Fail(err)
	}

	player := actions.CurrentPlayer(r)
	status, err := actions.CheckRequest(r, room, player)
	if refusal, ok := errors.AsType[actions.Refusal](err); ok {
		return backToTheHub(refusal.Error())
	}
	if err != nil {
		return web.Fail(err)
	}

	switch status {
	case models.RoomMember:
		return web.RedirectRoute("rooms.show", room.Code)
	case models.RoomRequested:
		place, err := actions.PlaceIn(r, room, player)
		if err != nil {
			return web.Fail(err)
		}
		game, _ := services.From(r).Games.Find(room.GameID)

		return inertia.Render("rooms/Waiting", inertia.Props{
			"channel": events.RoomChannel(room.ID),
			"room":    room.ID,
			"game":    game,
			"request": inertia.Props{"id": place.ID, "nickname": place.Nickname},
		})
	case models.RoomDeclined:
		return backToTheHub(declined)
	case models.RoomLapsed:
		return backToTheHub(lapsed)
	case models.RoomRemoved:
		return backToTheHub(actions.RemovedPlayer.Error())
	default:
		return web.RedirectRoute("home")
	}
}

// Destroy cancels the request.
func Destroy(r *web.Request) *web.Response {
	room, err := model.Query[models.Room]().FromRoute(r, "room")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.LeaveRoom(r, room, actions.CurrentPlayer(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func backToTheHub(why string) *web.Response {
	return web.RedirectRoute("home").WithError("live", why)
}
