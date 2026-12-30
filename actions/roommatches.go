package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/games"
)

const (
	NotInRoom    Refusal = "You aren't in this Room."
	MatchRunning Refusal = "A Match is being played."
	OnlyHost     Refusal = "Only the Host can start a Match."
	HostSets     Refusal = "Only the Host can change the settings."
	HostSwitches Refusal = "Only the Host can switch the Game."
	NotForRooms  Refusal = "This Game can't be played in a Room."
	NoRules      Refusal = "This Game can't be played yet."
	NotReady     Refusal = "Not everyone who plays is ready."
)

// RoomMatch returns the Room's latest Match with its Players, or nil before the first one
// and after one that was abandoned.
func RoomMatch(ctx context.Context, room models.Room) (*models.Match, error) {
	match, err := model.Query[models.Match]().
		WhereEq("room_id", room.ID).
		With("players").
		OrderByDesc("id").
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) || err == nil && match.Status == models.MatchAbandoned {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding a Room's Match: %w", err)
	}

	return &match, nil
}

// CheckStart returns the [Refusal] that keeps the Host from starting a Match, or nil.
// Starting counts as the Host being ready. playing is those of members who would play,
// as [Playing] has them.
func CheckStart(game games.Game, members, playing []models.RoomPlayer, hostID *int64) error {
	switch {
	case !game.Playable || game.Rules == nil:
		return NoRules
	case len(members) < game.MinPlayers:
		return Refusal(fmt.Sprintf("%s needs %d Players.", game.Name, game.MinPlayers))
	case len(playing) < game.MinPlayers:
		return Refusal(fmt.Sprintf("Pick %d Players to play.", game.MinPlayers))
	}

	for _, member := range playing {
		if !member.Ready && (hostID == nil || member.ID != *hostID) {
			return NotReady
		}
	}

	return nil
}

// StartRoomMatch begins a Match of the Room's Game, if player is its Host and it can.
func StartRoomMatch(ctx context.Context, room models.Room, player Player) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, members, err := lockForNextMatch(ctx, room, player, OnlyHost)
		if err != nil {
			return err
		}

		game, ok := services.From(ctx).OfferedGames().Find(locked.GameID)
		if !ok {
			return NoRules
		}
		playing, err := Playing(ctx, game, locked, members)
		if err != nil {
			return err
		}
		if err := CheckStart(game, members, playing, locked.HostID); err != nil {
			return err
		}

		var seated []Player
		for _, member := range playing {
			seated = append(seated, playerOf(member))
		}
		if len(seated) == 2 {
			if err := orderTurns(ctx, locked, seated); err != nil {
				return err
			}
		}
		if err := startMatch(ctx, game, &locked, seated); err != nil {
			return err
		}

		if err := clearForNextMatch(ctx, locked); err != nil {
			return err
		}

		return roomChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("starting a Room's Match: %w", err)
	}

	return nil
}

// orderTurns puts the one of two Players who starts first. That is either of them in
// their first Match of the Room's Game, and after that whoever didn't start the last one.
func orderTurns(ctx context.Context, room models.Room, pair []Player) error {
	query := matchesOf(pair[0].Identity, room.GameID).WhereEq("room_id", room.ID)
	last, err := playedBy(query, pair[1].Identity).With("players").OrderByDesc("id").First(ctx)

	var swap bool
	switch {
	case errors.Is(err, sql.ErrNoRows):
		swap = rand.IntN(2) == 1
	case err != nil:
		return err
	default:
		swap = slices.ContainsFunc(last.Players, func(seated models.MatchPlayer) bool {
			return seated.Seat == 0 && pair[0].Sat(seated)
		})
	}

	if swap {
		pair[0], pair[1] = pair[1], pair[0]
	}

	return nil
}

func checkNoMatchRunning(ctx context.Context, room models.Room) error {
	running, err := matchRunning(ctx, room)
	if err == nil && running {
		return MatchRunning
	}

	return err
}

func matchRunning(ctx context.Context, room models.Room) (bool, error) {
	match, err := RoomMatch(ctx, room)

	return match != nil && match.Status == models.MatchPlaying, err
}

// ChangeSettings sets what the Room's next Match gives each Turn or Round, and what
// running out costs, if player is its Host. Everyone then has to say they're ready again.
func ChangeSettings(ctx context.Context, room models.Room, player Player, timeLimit int, penalty games.Penalty) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, _, err := lockForNextMatch(ctx, room, player, HostSets)
		if err != nil {
			return err
		}
		if locked.TimeLimit == timeLimit && locked.Penalty == penalty {
			return nil
		}

		if err := model.Update(ctx, &locked, db.Values{"time_limit": timeLimit, "penalty": penalty}); err != nil {
			return err
		}
		if _, err = membersOf(locked).Update(ctx, db.Values{"ready": false}); err != nil {
			return err
		}

		return lobbyChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("changing a Room's settings: %w", err)
	}

	return nil
}

// RoomGames are the Games a Room can be set to.
func RoomGames(ctx context.Context) games.Catalog {
	return slices.DeleteFunc(services.From(ctx).OfferedGames(), func(game games.Game) bool {
		return !game.Playable || game.Section != games.Multiplayer
	})
}

// RoomGame finds one of the [RoomGames], and returns [NotForRooms] for any other.
func RoomGame(ctx context.Context, id games.ID) (games.Game, error) {
	game, ok := RoomGames(ctx).Find(id)
	if !ok {
		return games.Game{}, NotForRooms
	}

	return game, nil
}

// SwitchGame sets the Game of the Room's next Match, if player is its Host. The time
// limit and penalty go back to that Game's defaults, and everyone has to say they're
// ready again.
func SwitchGame(ctx context.Context, room models.Room, player Player, game games.Game) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, _, err := lockForNextMatch(ctx, room, player, HostSwitches)
		if err != nil {
			return err
		}
		if locked.GameID == game.ID {
			return nil
		}

		changes := db.Values{"game_id": game.ID, "time_limit": games.DefaultTimeLimit, "penalty": game.DefaultPenalty}
		if err := model.Update(ctx, &locked, changes); err != nil {
			return err
		}

		if err := clearForNextMatch(ctx, locked); err != nil {
			return err
		}

		return lobbyChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("switching a Room's Game: %w", err)
	}

	return nil
}

// clearForNextMatch forgets who is ready and who the Host picked, which hold for one Match.
func clearForNextMatch(ctx context.Context, room models.Room) error {
	if err := model.Update(ctx, &room, db.Values{"picks_open": false}); err != nil {
		return err
	}
	_, err := membersOf(room).Update(ctx, db.Values{"ready": false, "picked": false})

	return err
}

// SetReady records whether player is ready for the next Match.
func SetReady(ctx context.Context, room models.Room, player Player, ready bool) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		_, members, err := lockOpenRoom(ctx, room)
		if err != nil {
			return err
		}
		me, ok := player.in(members)
		if !ok {
			return NotInRoom
		}
		if err := checkNoMatchRunning(ctx, room); err != nil {
			return err
		}

		if err := model.Update(ctx, &me, db.Values{"ready": ready}); err != nil {
			return err
		}

		return lobbyChanged(ctx, room.ID)
	})
	if err != nil {
		return fmt.Errorf("setting a Player ready: %w", err)
	}

	return nil
}

// lockOpenRoom holds an open Room still, so that it can't change meanwhile, and lists
// who is in it.
func lockOpenRoom(ctx context.Context, room models.Room) (models.Room, []models.RoomPlayer, error) {
	locked, err := lockRoom(ctx, room.ID)
	if err != nil {
		return models.Room{}, nil, err
	}
	if locked.ClosedAt != nil {
		return models.Room{}, nil, RoomClosed
	}

	members, err := RoomPlayers(ctx, locked)

	return locked, members, err
}

// lockForHost is lockOpenRoom for what only the Host may do: anyone else gets refusal.
func lockForHost(ctx context.Context, room models.Room, player Player, refusal Refusal) (models.Room, []models.RoomPlayer, error) {
	locked, members, err := lockOpenRoom(ctx, room)
	if err != nil {
		return models.Room{}, nil, err
	}
	if me, ok := player.in(members); !ok || !locked.HostedBy(me) {
		return locked, members, refusal
	}

	return locked, members, nil
}

// lockForNextMatch is lockForHost for what is only done between Matches. Someone who
// isn't in the Room at all is told that instead.
func lockForNextMatch(ctx context.Context, room models.Room, player Player, refusal Refusal) (models.Room, []models.RoomPlayer, error) {
	locked, members, err := lockForHost(ctx, room, player, refusal)
	if _, in := player.in(members); errors.Is(err, refusal) && !in {
		err = NotInRoom
	}
	if err == nil {
		err = checkNoMatchRunning(ctx, locked)
	}

	return locked, members, err
}

// ChooseInRoom applies player's choice to the Room's Match. A choice that isn't
// allowed returns a [games.Refusal].
func ChooseInRoom(ctx context.Context, room models.Room, player Player, choice int, step *int) error {
	match, err := RoomMatch(ctx, room)
	if err != nil {
		return err
	}
	// Whoever left is out of the Match, even while waiting to be let back into the Room.
	member, err := inRoom(ctx, room, player)
	if err != nil {
		return err
	}

	mine := -1
	if match != nil && member {
		mine = slices.IndexFunc(match.Players, player.Sat)
	}
	if mine < 0 {
		return games.Refusal("You aren't playing this Match.")
	}

	return Choose(ctx, match.ID, match.Players[mine].Seat, choice, step)
}
