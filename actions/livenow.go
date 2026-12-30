package actions

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/games"
)

const (
	HostLists    Refusal = "Only the Host can hide or show the Room."
	RoomHidden   Refusal = "This Room is hidden."
	NoMatchToAsk Refusal = "This Room has no Match running, so it can't be asked into from here."
)

// LiveMatch is a running Match that the Live Now list shows.
type LiveMatch struct {
	Room models.Room
	// Members are those in the Room, who need not all be playing.
	Members []models.RoomPlayer
	// Match has its Players in the order of their seats.
	Match   models.Match
	Summary games.Summary
	// Wins is how often each seat has won at the Game in the Room, if the Summary
	// calls for it.
	Wins map[int]int
	// Yours is what the Player asking is to the Room, if they are in it or waiting to be.
	Yours models.RoomPlayerStatus
}

func (m LiveMatch) Full() bool {
	return len(m.Members) >= models.RoomCapacity
}

func (m LiveMatch) Leads(seat int) bool {
	return slices.Contains(m.Summary.Leaders, seat)
}

// Score is the seat's wins in the Room for a Game that keeps no score of its own, and
// otherwise its points if it leads, or nil.
func (m LiveMatch) Score(seat int) *int {
	switch {
	case m.Summary.RoomWins:
		return new(m.Wins[seat])
	case m.Leads(seat):
		return &m.Summary.Points
	}

	return nil
}

// LiveNow lists the Matches being played in the Rooms that are shown, to player.
func LiveNow(ctx context.Context, player Player) ([]LiveMatch, error) {
	rooms, err := model.Query[models.Room]().
		WhereNull("closed_at").
		WhereEq("hidden", false).
		WhereRaw("exists (select 1 from matches where matches.room_id = rooms.id and matches.status = ?)", models.MatchPlaying).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the Rooms with a Match running: %w", err)
	}

	var listed []LiveMatch
	for _, room := range rooms {
		if !offered(ctx, room) {
			continue
		}
		// Nobody may have looked at it for a while, so its Match may be over by now.
		if err := bringUpToDate(ctx, &room); err != nil {
			return nil, err
		}
		match, err := RoomMatch(ctx, room)
		if err != nil {
			return nil, err
		}
		if room.ClosedAt != nil || match == nil || match.Status != models.MatchPlaying {
			continue
		}

		live, err := liveMatch(ctx, room, *match)
		if err != nil {
			return nil, err
		}
		place, err := PlaceIn(ctx, room, player)
		if err != nil {
			return nil, err
		}
		if place.Status == models.RoomMember || place.Status == models.RoomRequested {
			live.Yours = place.Status
		}
		listed = append(listed, live)
	}

	return listed, nil
}

func liveMatch(ctx context.Context, room models.Room, match models.Match) (LiveMatch, error) {
	slices.SortFunc(match.Players, func(a, b models.MatchPlayer) int { return a.Seat - b.Seat })

	state, err := matchState(ctx, match)
	if err != nil {
		return LiveMatch{}, err
	}
	live := LiveMatch{Room: room, Match: match, Summary: state.Summary()}

	live.Members, err = RoomPlayers(ctx, room)
	if err == nil && live.Summary.RoomWins {
		live.Wins, err = roomWins(ctx, match)
	}

	return live, err
}

// roomWins counts, for each seat of a Room's Match, the Matches of its Game that the
// Player there has won in that Room.
func roomWins(ctx context.Context, match models.Match) (map[int]int, error) {
	finished, err := model.Query[models.Match]().
		WhereEq("room_id", *match.RoomID).
		WhereEq("game_id", match.GameID).
		WhereEq("status", models.MatchFinished).
		With("players").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting the wins in a Room: %w", err)
	}

	wins := map[int]int{}
	for _, seated := range match.Players {
		player := Player{Identity: seated.Identity()}
		for _, past := range finished {
			if slices.ContainsFunc(past.Players, func(other models.MatchPlayer) bool {
				return other.Outcome != nil && *other.Outcome == games.Won && player.Sat(other)
			}) {
				wins[seated.Seat]++
			}
		}
	}

	return wins, nil
}

// SetListed has the Host put the Room on the Live Now list, or hide it from it.
func SetListed(ctx context.Context, room models.Room, host Player, listed bool) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, _, err := lockForHost(ctx, room, host, HostLists)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &locked, db.Values{"hidden": !listed}); err != nil {
			return err
		}

		return roomChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("showing or hiding a Room: %w", err)
	}

	return nil
}

// AskFromList makes a Join Request from the Live Now list, whose Players don't have
// the code: unlike [JoinRoom] it never lets one straight in. One who is in the Room,
// or waiting to be, is left as they are.
func AskFromList(ctx context.Context, room models.Room, player Player) error {
	if err := bringUpToDate(ctx, &room); err != nil {
		return err
	}

	return arrive(ctx, room, player, func(ctx context.Context, room models.Room) (models.RoomPlayerStatus, error) {
		if room.Hidden {
			return "", RoomHidden
		}

		// Only a running Match, with someone to answer, makes an arrival wait.
		status, err := statusOnArrival(ctx, room)
		if err == nil && status != models.RoomRequested {
			err = NoMatchToAsk
		}

		return status, err
	})
}

// CheckRequest is what a Player who asked to join from the Live Now list does while
// they wait. It checks them in and returns what they are to the Room by now.
func CheckRequest(ctx context.Context, room models.Room, player Player) (models.RoomPlayerStatus, error) {
	if err := bringUpToDate(ctx, &room); err != nil {
		return "", err
	}
	if room.ClosedAt != nil {
		return "", RoomClosed
	}
	if !offered(ctx, room) {
		return "", NeedsSockets
	}

	status, err := checkIn(ctx, room, player)
	if err != nil || status != "" {
		return status, err
	}

	place, err := PlaceIn(ctx, room, player)

	return place.Status, err
}
