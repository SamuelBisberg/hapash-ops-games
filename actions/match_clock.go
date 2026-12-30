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

	state, err := matchState(ctx, match)
	if err != nil {
		return false, err
	}
	before, err := json.Marshal(state, json.Deterministic(true))
	if err != nil {
		return false, err
	}

	now := date.Now(ctx)
	gone := departures(seated, places, now)
	// In the order it happened: a Player's Turn may have run out before they went.
	timedOut := false
	for _, departed := range gone {
		timedOut = runOut(state, &match, departed.at) || timedOut
		play(&match, state, departed.at, func() { state.Remove(departed.seat) })
	}
	// Nobody is left to play it out, and time didn't end it before the last of them went.
	if len(gone) == len(seated) && !timedOut {
		return true, model.Update(ctx, &match, db.Values{"status": models.MatchAbandoned, "ended_at": now, "deadline": nil})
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
		player := Player{Identity: s.Identity()}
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

// runOut applies the time limits that had run out by until, and reports whether that
// ended the Match. Each Turn or Round starts when the last one's time ended, however long
// it is before anyone looks.
func runOut(state games.State, match *models.Match, until time.Time) (ended bool) {
	for state.Results() == nil && match.Deadline != nil && !match.Deadline.After(until) {
		state.Expire(*match.Penalty)
		match.Deadline = new(match.Deadline.Add(timeLimit(*match)))
		ended = state.Results() != nil
	}

	return ended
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
