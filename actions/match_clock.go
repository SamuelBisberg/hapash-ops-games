package actions

import (
	"context"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/games"
)

// departure is a seat whose Player is no longer in the Room, and when they went.
type departure struct {
	seat int
	at   time.Time
}

// settleMatch applies what has happened to the running Match of a Room, which is locked,
// since it was last looked at: time limits that ran out, and Players who have gone. It
// reports whether that changed the Match.
func settleMatch(ctx context.Context, room models.Room) (changed bool, err error) {
	match, err := model.Query[models.Match]().
		WhereEq("room_id", room.ID).
		WhereEq("status", models.MatchPlaying).
		LockForUpdate().
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("finding the running Match: %w", err)
	}

	seated, err := model.Query[models.MatchPlayer]().WhereEq("match_id", match.ID).Get(ctx)
	if err != nil {
		return false, err
	}
	places, err := model.Query[models.RoomPlayer]().WhereEq("room_id", room.ID).Get(ctx)
	if err != nil {
		return false, err
	}

	now := date.Now(ctx)
	gone := departures(seated, places, now)
	// Nobody is left to play it out.
	if len(gone) == len(seated) {
		return true, model.Update(ctx, &match, db.Values{"status": models.MatchAbandoned, "ended_at": now, "deadline": nil})
	}

	state, err := matchState(ctx, match)
	if err != nil {
		return false, err
	}
	before, err := json.Marshal(state, json.Deterministic(true))
	if err != nil {
		return false, err
	}

	// In the order it happened: a Player's Turn may have run out before they went.
	for _, departed := range gone {
		runOut(state, &match, departed.at)
		play(&match, state, departed.at, func() { state.Remove(departed.seat) })
	}
	runOut(state, &match, now)

	after, err := json.Marshal(state, json.Deterministic(true))
	if err != nil || string(after) == string(before) {
		return false, err
	}

	return true, saveState(ctx, &match, state)
}

// departures lists the seats whose Players aren't in the Room, the first to go first.
func departures(seated []models.MatchPlayer, places []models.RoomPlayer, now time.Time) []departure {
	var gone []departure
	for _, s := range seated {
		// A deleted Account leaves neither an Account nor a key, so no place is theirs.
		player := Player{UserID: s.UserID, GuestKey: s.GuestKey}
		at := now
		if place, ok := player.in(places); ok {
			if place.Status == models.RoomMember {
				continue
			}
			// Someone who stopped checking in went before anyone noticed.
			if silent := place.LastSeenAt.Add(goneAfter); silent.Before(now) {
				at = silent
			}
		}
		gone = append(gone, departure{seat: s.Seat, at: at})
	}
	slices.SortStableFunc(gone, func(a, b departure) int { return a.at.Compare(b.at) })

	return gone
}

// runOut applies the time limits that had run out by until. Each Turn or Round starts when
// the last one's time ended, however long it is before anyone looks.
func runOut(state games.State, match *models.Match, until time.Time) {
	for state.Results() == nil && match.Deadline != nil && !match.Deadline.After(until) {
		state.Expire(*match.Penalty)
		match.Deadline = new(match.Deadline.Add(timeLimit(*match)))
	}
}

// play does act, and gives a Turn or Round that it begins the whole time limit, from at.
func play(match *models.Match, state games.State, at time.Time, act func()) {
	step := state.Step()
	act()
	if state.Step() != step && match.TimeLimit != nil {
		match.Deadline = new(at.Add(timeLimit(*match)))
	}
}

func timeLimit(match models.Match) time.Duration {
	return time.Duration(*match.TimeLimit) * time.Second
}
