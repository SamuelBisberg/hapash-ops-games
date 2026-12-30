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
// where the Game takes fewer, those the Host picked and then those waiting longest.
func Playing(ctx context.Context, game games.Game, room models.Room, members []models.RoomPlayer) ([]models.RoomPlayer, error) {
	if len(members) <= game.MaxPlayers {
		return members, nil
	}

	queue, err := longestWaiting(ctx, room, members)
	if err != nil {
		return nil, err
	}
	picked := slices.DeleteFunc(slices.Clone(queue), func(p models.RoomPlayer) bool { return p.Picked == nil || !*p.Picked })
	unsaid := slices.DeleteFunc(queue, func(p models.RoomPlayer) bool { return p.Picked != nil })
	chosen := append(picked, unsaid...)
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
		player := Player{UserID: member.UserID, GuestKey: member.GuestKey}
		since := []time.Time{member.JoinedAt}
		for _, match := range matches {
			ended := now
			if match.EndedAt != nil {
				ended = *match.EndedAt
			}
			if !ended.Before(member.JoinedAt) && slices.ContainsFunc(match.Players, player.Sat) {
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

		// A pick that leaves a place open is one the Host is part way through, so nobody
		// else is to fill it. A full one says nothing of the others, who can then take
		// the place of a picked Player who goes.
		var others *bool
		if len(places) < game.MaxPlayers {
			others = new(false)
		}
		if _, err := membersOf(locked).Update(ctx, db.Values{"picked": others}); err != nil {
			return err
		}
		if _, err = membersOf(locked).WhereIn("id", places).Update(ctx, db.Values{"picked": true}); err != nil {
			return err
		}

		return lobbyChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("picking who plays: %w", err)
	}

	return nil
}
