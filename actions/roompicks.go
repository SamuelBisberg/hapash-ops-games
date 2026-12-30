package actions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/games"
)

const HostPicks Refusal = "Only the Host can pick who plays."

// Playing is which of a Room's members play the next Match. That is all of them, or,
// where the Game takes fewer, those the Host picked and then, unless the Host left a
// place open, those waiting longest.
func Playing(ctx context.Context, game games.Game, room models.Room, members []models.RoomPlayer) ([]models.RoomPlayer, error) {
	if len(members) <= game.MaxPlayers {
		return members, nil
	}

	queue, err := longestWaiting(ctx, room, members)
	if err != nil {
		return nil, err
	}
	chosen := slices.DeleteFunc(slices.Clone(queue), func(p models.RoomPlayer) bool { return !p.Picked })
	if !room.PicksOpen {
		chosen = append(chosen, slices.DeleteFunc(queue, func(p models.RoomPlayer) bool { return p.Picked })...)
	}
	chosen = chosen[:min(len(chosen), game.MaxPlayers)]

	// Listed as they are in the Room.
	return slices.DeleteFunc(slices.Clone(members), func(member models.RoomPlayer) bool {
		return !slices.ContainsFunc(chosen, func(p models.RoomPlayer) bool { return p.ID == member.ID })
	}), nil
}

// longestWaiting orders members by how long they have waited to play, the longest first.
// One waits from coming into the Room, and again from the end of each Match they play.
// Of those who have waited as long, the one who had waited longer before that is first.
func longestWaiting(ctx context.Context, room models.Room, members []models.RoomPlayer) ([]models.RoomPlayer, error) {
	matches, err := model.Query[models.Match]().WhereEq("room_id", room.ID).With("players").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing a Room's Matches: %w", err)
	}

	// One moment for all of them, so that those still playing have waited alike.
	now := date.Now(ctx)
	// When each began to wait, the latest time first.
	waits := map[int64][]time.Time{}
	for _, member := range members {
		since := []time.Time{member.JoinedAt}
		for _, match := range matches {
			ended := now
			if match.EndedAt != nil {
				ended = *match.EndedAt
			}
			if StillSeated(member, match) {
				since = slices.Insert(since, 0, ended)
			}
		}
		waits[member.ID] = since
	}

	queue := slices.Clone(members)
	slices.SortStableFunc(queue, func(a, b models.RoomPlayer) int {
		return slices.CompareFunc(waits[a.ID], waits[b.ID], time.Time.Compare)
	})

	return queue, nil
}

// StillSeated reports whether the Player of place has a seat at match that is still theirs.
// One who has come into the Room since it started has none: leaving gave up any they had.
func StillSeated(place models.RoomPlayer, match models.Match) bool {
	return !place.JoinedAt.After(match.StartedAt) && slices.ContainsFunc(match.Players, playerOf(place).Sat)
}

// PickPlayers has the Host choose who plays the next Match, in a Room with more members
// than its Game takes. places are the IDs of the places of those picked.
func PickPlayers(ctx context.Context, room models.Room, player Player, places []int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, members, err := lockOpenRoom(ctx, room)
		if err != nil {
			return err
		}

		me, ok := player.in(members)
		if !ok {
			return NotInRoom
		}
		if !locked.HostedBy(me) {
			return HostPicks
		}
		if err := checkNoMatchRunning(ctx, locked); err != nil {
			return err
		}

		game, ok := services.From(ctx).Games.Find(locked.GameID)
		if !ok {
			return NoRules
		}
		if len(places) > game.MaxPlayers {
			return Refusal(fmt.Sprintf("%s takes %d Players.", game.Name, game.MaxPlayers))
		}
		if len(members) <= game.MaxPlayers {
			return nil
		}

		if _, err := membersOf(locked).Update(ctx, db.Values{"picked": false}); err != nil {
			return err
		}
		if _, err = membersOf(locked).WhereIn("id", places).Update(ctx, db.Values{"picked": true}); err != nil {
			return err
		}
		// A pick that leaves a place open is one the Host is part way through, so nobody
		// else is to fill it, someone who comes in afterwards included.
		open := len(places) < game.MaxPlayers
		if err := model.Update(ctx, &locked, db.Values{"picks_open": open}); err != nil {
			return err
		}

		return lobbyChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("picking who plays: %w", err)
	}

	return nil
}
