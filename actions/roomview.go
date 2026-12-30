package actions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/date"

	"app/models"
	"app/support/games"
)

// RoomView is how a Room stands to one of the Players in it.
type RoomView struct {
	Members []RoomMember
	// Playing is true while a Match is being played.
	Playing bool
	// Match is the latest Match, or nil if the Player didn't play in it.
	Match *MatchSeat
	// Requests, Games and StartRefusal are for the Host alone, and the last two only
	// between Matches.
	Requests     []models.RoomPlayer
	Games        games.Catalog
	StartRefusal *Refusal
}

// RoomMember is one of those in a Room.
type RoomMember struct {
	Place models.RoomPlayer
	Host  bool
	You   bool
	// Plays is false for those who sit the next Match out, as the Game takes no more.
	Plays bool
	// Waits is true for those who aren't in the Match being played.
	Waits bool
}

// MatchSeat is a Match as one of those who played in it sees it.
type MatchSeat struct {
	Match models.Match
	Seat  int
	Board any
	// Step is the Turn or Round being played.
	Step int
	// SecondsLeft is how long the Turn or Round still has, or nil once the Match is over.
	SecondsLeft *float64
}

// ViewRoom is room, whose Game is game, as player sees it.
func ViewRoom(ctx context.Context, room models.Room, game games.Game, player Player) (RoomView, error) {
	var view RoomView

	members, err := RoomPlayers(ctx, room)
	if err != nil {
		return view, err
	}
	match, err := RoomMatch(ctx, room)
	if err != nil {
		return view, err
	}
	playing, err := Playing(ctx, game, room, members)
	if err != nil {
		return view, err
	}

	view.Playing = match != nil && match.Status == models.MatchPlaying
	for _, member := range members {
		view.Members = append(view.Members, RoomMember{
			Place: member,
			Host:  room.HostedBy(member),
			You:   player.Is(member),
			Plays: slices.ContainsFunc(playing, func(other models.RoomPlayer) bool { return other.ID == member.ID }),
			Waits: view.Playing && !stillSeated(member, *match),
		})
	}
	if match != nil {
		view.Match, err = seatOf(ctx, *match, player)
		if err != nil {
			return view, err
		}
	}

	if me, ok := player.in(members); !ok || !room.HostedBy(me) {
		return view, nil
	}

	view.Requests, err = JoinRequests(ctx, room)
	if err != nil || view.Playing {
		return view, err
	}
	view.Games = RoomGames(ctx)
	if refusal, ok := errors.AsType[Refusal](CheckStart(game, members, playing, room.HostID)); ok {
		view.StartRefusal = &refusal
	}

	return view, nil
}

// seatOf is match from player's seat, or nil if they have none.
func seatOf(ctx context.Context, match models.Match, player Player) (*MatchSeat, error) {
	mine := slices.IndexFunc(match.Players, player.Sat)
	if mine < 0 {
		return nil, nil
	}

	seat := &MatchSeat{Match: match, Seat: match.Players[mine].Seat}
	var err error
	seat.Board, seat.Step, err = MatchView(ctx, match, seat.Seat)
	if err != nil {
		return nil, err
	}
	if match.Deadline != nil {
		seat.SecondsLeft = new(max(match.Deadline.Sub(date.Now(ctx)).Seconds(), 0))
	}

	return seat, nil
}
