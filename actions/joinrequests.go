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

var inOrWaiting = []any{models.RoomMember, models.RoomRequested}

// An empty Room has nobody to ask, even with a Match still marked as running.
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

// Only a Host's yes gives a requester the Room's code, so with nobody left to say it the
// requests are dropped rather than granted.
func lapseRequests(ctx context.Context, room models.Room) (bool, error) {
	lapsed, err := requestsTo(room).Update(ctx, db.Values{"status": models.RoomLapsed})

	return lapsed > 0, err
}

func JoinRequests(ctx context.Context, room models.Room) ([]models.RoomPlayer, error) {
	requests, err := requestsTo(room).OrderBy("joined_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing a Room's Join Requests: %w", err)
	}

	return requests, nil
}

func AcceptJoinRequest(ctx context.Context, room models.Room, host Player, placeID int64) error {
	return answerJoinRequest(ctx, room, host, placeID, func(ctx context.Context, request *models.RoomPlayer) error {
		if err := CheckRoomHasSpace(ctx, room); err != nil {
			return err
		}

		return letIn(ctx, request)
	})
}

func DeclineJoinRequest(ctx context.Context, room models.Room, host Player, placeID int64) error {
	return answerJoinRequest(ctx, room, host, placeID, func(ctx context.Context, request *models.RoomPlayer) error {
		return model.Update(ctx, request, db.Values{"status": models.RoomDeclined})
	})
}

// A request that has lapsed or been answered already is left alone, as the Host's list
// may be behind.
func answerJoinRequest(
	ctx context.Context,
	room models.Room,
	host Player,
	placeID int64,
	answer func(context.Context, *models.RoomPlayer) error,
) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, _, err := lockForHost(ctx, room, host, HostAnswers)
		if err != nil {
			return err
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

func letIn(ctx context.Context, request *models.RoomPlayer) error {
	return model.Update(ctx, request, db.Values{"status": models.RoomMember, "joined_at": date.Now(ctx)})
}

func requestsTo(room models.Room) *model.Builder[models.RoomPlayer] {
	return model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).WhereEq("status", models.RoomRequested)
}
