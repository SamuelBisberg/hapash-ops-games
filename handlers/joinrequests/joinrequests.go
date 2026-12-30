// Package joinrequests lets a Room's Host answer the Players who ask to join during a Match.
package joinrequests

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/rooms"
	"app/models"
)

// Update accepts a Join Request.
func Update(r *web.Request) *web.Response {
	return answer(r, actions.AcceptJoinRequest)
}

// Destroy declines one.
func Destroy(r *web.Request) *web.Response {
	return answer(r, actions.DeclineJoinRequest)
}

func answer(r *web.Request, give func(context.Context, models.Room, actions.Player, int64) error) *web.Response {
	room, _, err := actions.FindRoom(r, r.PathValue("code"))
	if err != nil {
		return rooms.TurnedAway(err)
	}

	place, err := model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).FromRoute(r, "player")
	if err != nil {
		return web.Fail(err)
	}

	err = give(r, room, actions.CurrentPlayer(r), place.ID)
	refusal, refused := errors.AsType[actions.Refusal](err)
	switch {
	case refused && refusal == actions.HostAnswers:
		return web.Abort(http.StatusForbidden)
	case refused:
		return web.Invalid("request", refusal.Error())
	case err != nil:
		return web.Fail(err)
	}

	return web.RedirectRoute("rooms.show", room.Code)
}
