package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const HostAnswers Refusal = "Only the Host can answer Join Requests."

// inOrWaiting is the statuses of those who are in a Room or waiting to be let in,
// whose browsers check in and whose Nicknames are taken.
var inOrWaiting = []any{models.RoomMember, models.RoomRequested}

// statusOnArrival is what someone arriving at room becomes: a member, or, while a
// Match is being played, one who asks the Host. An empty Room has nobody to ask.
func statusOnArrival(ctx context.Context, room models.Room) (models.RoomPlayerStatus, error) {
	running, err := matchRunning(ctx, room)
	if err != nil || !running {
		return models.RoomMember, err
	}

	answerable, err := membersOf(room).Exists(ctx)
	if err != nil || !answerable {
		return models.RoomMember, err
	}

	return models.RoomRequested, nil
}

// letInTheFirstWaiting brings in whoever has waited longest to be let into room,
// when nobody is left in it to answer them.
func letInTheFirstWaiting(ctx context.Context, room models.Room) ([]models.RoomPlayer, error) {
	requests, err := JoinRequests(ctx, room)
	if err != nil || len(requests) == 0 {
		return nil, err
	}

	first := requests[0]

	return []models.RoomPlayer{first}, letIn(ctx, &first)
}

// JoinRequests lists who waits for the Host to let them into room, the longest waiting first.
func JoinRequests(ctx context.Context, room models.Room) ([]models.RoomPlayer, error) {
	requests, err := requestsTo(room).OrderBy("joined_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing a Room's Join Requests: %w", err)
	}

	return requests, nil
}

// AcceptJoinRequest has the Host let in the Player whose place has this ID. It returns
// [HostAnswers] to anyone else.
func AcceptJoinRequest(ctx context.Context, room models.Room, host Player, placeID int64) error {
	return answerJoinRequest(ctx, room, host, placeID, func(ctx context.Context, request *models.RoomPlayer) error {
		if err := CheckRoomHasSpace(ctx, room); err != nil {
			return err
		}

		return letIn(ctx, request)
	})
}

// DeclineJoinRequest has the Host turn down the Player whose place has this ID. It
// returns [HostAnswers] to anyone else.
func DeclineJoinRequest(ctx context.Context, room models.Room, host Player, placeID int64) error {
	return answerJoinRequest(ctx, room, host, placeID, func(ctx context.Context, request *models.RoomPlayer) error {
		return model.Update(ctx, request, db.Values{"status": models.RoomDeclined})
	})
}

// answerJoinRequest answers a request that is still waiting. One that has lapsed or
// been answered already is left alone.
func answerJoinRequest(
	ctx context.Context,
	room models.Room,
	host Player,
	placeID int64,
	answer func(context.Context, *models.RoomPlayer) error,
) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, members, err := lockOpenRoom(ctx, room)
		if err != nil {
			return err
		}
		if asking, ok := host.in(members); !ok || !locked.HostedBy(asking) {
			return HostAnswers
		}

		request, err := requestsTo(locked).WhereEq("id", placeID).First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		if err := answer(ctx, &request); err != nil {
			return err
		}

		return roomChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("answering a Join Request: %w", err)
	}

	return nil
}

// letIn makes a member of a Player who asked to be one, the newest in the Room.
func letIn(ctx context.Context, request *models.RoomPlayer) error {
	return model.Update(ctx, request, db.Values{"status": models.RoomMember, "joined_at": date.Now(ctx)})
}

func requestsTo(room models.Room) *model.Builder[models.RoomPlayer] {
	return model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).WhereEq("status", models.RoomRequested)
}
