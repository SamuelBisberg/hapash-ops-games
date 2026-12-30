package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// A browser checks in every second or two, but its timers may be slowed to once a
// minute in a background tab.
const goneAfter = 2 * time.Minute

// A Room closes once no Player has done anything for this long.
const closesAfter = time.Hour

// bringUpToDate applies what has fallen due in a Room since it was last looked at.
// Nothing runs on a timer, so this comes before a Room is read or changed. It commits
// on its own, so that it stays applied when what follows is refused.
func bringUpToDate(ctx context.Context, room *models.Room) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockRoom(ctx, room.ID)
		if err != nil {
			return err
		}
		*room = locked
		if room.ClosedAt != nil {
			return nil
		}

		now := date.Now(ctx)
		silent := model.Query[models.RoomPlayer]().
			WhereEq("room_id", room.ID).
			WhereIn("status", inOrWaiting).
			Where("last_seen_at", "<=", now.Add(-goneAfter))
		if err := takeOut(ctx, room, silent, models.RoomLeft); err != nil {
			return err
		}

		// Closed only afterwards, so that no Match is left running in a closed Room.
		if now.Sub(room.LastActivityAt) >= closesAfter {
			if err := model.Update(ctx, room, db.Values{"closed_at": now}); err != nil {
				return err
			}

			return roomChanged(ctx, room.ID)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("bringing a Room up to date: %w", err)
	}

	return nil
}

// checkIn notes that the browser of a Player who is in room, or waiting to be, was
// just here. It returns which of the two they are, or "" for neither.
func checkIn(ctx context.Context, room models.Room, player Player) (models.RoomPlayerStatus, error) {
	place, err := placeOf(room, player).WhereIn("status", inOrWaiting).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err == nil {
		err = model.Update(ctx, &place, db.Values{"last_seen_at": date.Now(ctx)})
	}
	if err != nil {
		return "", fmt.Errorf("checking a Player in: %w", err)
	}

	return place.Status, nil
}

func noteActivity(ctx context.Context, room *models.Room) error {
	if err := model.Update(ctx, room, db.Values{"last_activity_at": date.Now(ctx)}); err != nil {
		return fmt.Errorf("noting what a Player did in a Room: %w", err)
	}

	return nil
}

// LeaveRoom takes the Player out of room, or drops their Join Request.
func LeaveRoom(ctx context.Context, room models.Room, player Player) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockRoom(ctx, room.ID)
		if err != nil {
			return err
		}

		return takeOut(ctx, &locked, placeOf(locked, player).WhereIn("status", inOrWaiting), models.RoomLeft)
	})
	if err != nil {
		return fmt.Errorf("leaving a Room: %w", err)
	}

	return nil
}

// RemoveFromRoom has the Host put the Player whose place has this ID out of the Room,
// for good. It returns [HostRemoves] to anyone else.
func RemoveFromRoom(ctx context.Context, room models.Room, host Player, placeID int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, members, err := lockOpenRoom(ctx, room)
		if err != nil {
			return err
		}
		if asking, ok := host.in(members); !ok || !locked.HostedBy(asking) {
			return HostRemoves
		}

		place := model.Query[models.RoomPlayer]().WhereEq("room_id", locked.ID).WhereEq("id", placeID)

		return takeOut(ctx, &locked, place, models.RoomRemoved)
	})
	if err != nil {
		return fmt.Errorf("removing a Player from a Room: %w", err)
	}

	return nil
}

// refuseRemoved returns [RemovedPlayer] for someone the Host has removed from room.
func refuseRemoved(ctx context.Context, room models.Room, player Player) error {
	removed, err := placeOf(room, player).WhereEq("status", models.RoomRemoved).Exists(ctx)
	if err != nil {
		return fmt.Errorf("looking for a removed Player: %w", err)
	}
	if removed {
		return RemovedPlayer
	}

	return nil
}

// takeOut gives the places that which finds in room, which is locked, the status of
// those who have gone, and then brings the running Match up to date.
func takeOut(ctx context.Context, room *models.Room, which *model.Builder[models.RoomPlayer], status models.RoomPlayerStatus) error {
	taken, err := which.Update(ctx, db.Values{"status": status})
	if err != nil {
		return err
	}

	handedOn, err := passOnHost(ctx, room)
	if err != nil {
		return err
	}

	played, err := settleMatch(ctx, *room)
	if err != nil || taken == 0 && !handedOn && !played {
		return err
	}

	return roomChanged(ctx, room.ID)
}

// passOnHost makes the Player longest in the Room its Host, if the Host isn't in it.
// An empty Room keeps its last one until someone comes in, as one who waits to does.
// It reports whether that changed anything, letting in someone who waited included.
func passOnHost(ctx context.Context, room *models.Room) (changed bool, err error) {
	present, err := RoomPlayers(ctx, *room)
	if err == nil && len(present) == 0 {
		present, err = letInTheFirstWaiting(ctx, *room)
		changed = len(present) > 0
	}
	if err != nil || len(present) == 0 || slices.ContainsFunc(present, room.HostedBy) {
		return changed, err
	}

	return true, model.Update(ctx, room, db.Values{"host_id": present[0].ID})
}

// placeOf finds the Player's row in room, whatever its status.
func placeOf(room models.Room, player Player) *model.Builder[models.RoomPlayer] {
	query := model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID)
	if player.UserID != nil {
		return query.WhereEq("user_id", *player.UserID)
	}

	return query.WhereEq("guest_key", *player.GuestKey)
}
