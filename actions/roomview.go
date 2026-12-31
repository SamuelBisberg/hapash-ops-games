package actions

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/date"

	"app/models"
	"app/support/games"
)

type RoomView struct {
	Members []RoomMember
	Playing bool
	// Match is nil if the Player didn't play in the latest one.
	Match *MatchSeat
	// Requests, Games and StartRefusal are for the Host alone, and the last two only
	// between Matches.
	Requests     []models.RoomPlayer
	Games        games.Catalog
	StartRefusal *Refusal
}

type RoomMember struct {
	Place models.RoomPlayer
	Host  bool
	You   bool
	// Plays is false for those who sit the next Match out, as the Game takes no more.
	Plays bool
	Waits bool
}

type MatchSeat struct {
	Match models.Match
	// GameName is the Match's own, which the Room may since have switched from.
	GameName string
	Seat     int
	Board    any
	Step     int
	// SecondsLeft is nil once the Match is over.
	SecondsLeft *float64
}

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
	view.Games, err = AsNamed(ctx, RoomGames(ctx))
	if err != nil {
		return view, err
	}
	if refusal, ok := errors.AsType[Refusal](CheckStart(game, members, playing, room.HostID)); ok {
		view.StartRefusal = &refusal
	}

	return view, nil
}

func seatOf(ctx context.Context, match models.Match, player Player) (*MatchSeat, error) {
	mine := slices.IndexFunc(match.Players, player.Sat)
	if mine < 0 {
		return nil, nil
	}

	seat := &MatchSeat{Match: match, Seat: match.Players[mine].Seat}
	game, err := NamedGame(ctx, match.GameID)
	if err != nil {
		return nil, err
	}
	seat.GameName = game.Name
	seat.Board, seat.Step, err = MatchView(ctx, match, seat.Seat)
	if err != nil {
		return nil, err
	}
	if match.Deadline != nil {
		seat.SecondsLeft = new(max(match.Deadline.Sub(date.Now(ctx)).Seconds(), 0))
	}

	return seat, nil
}
