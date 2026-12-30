package actions

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/games"
)

// CurrentMatchPlayer is the Player making the request, as they would sit down to a Match.
func CurrentMatchPlayer(r *web.Request) models.MatchPlayer {
	player := CurrentPlayer(r)
	seated := models.MatchPlayer{UserID: player.UserID, GuestKey: player.GuestKey}
	// A Guest is never asked for a Nickname to play alone.
	if player.UserID != nil {
		seated.Nickname = &player.Nickname
	}

	return seated
}

// CurrentSoloMatch returns the Single-player Match that player is at: the latest they
// haven't abandoned, or nil.
func CurrentSoloMatch(ctx context.Context, game games.ID, player models.MatchPlayer) (*models.Match, error) {
	match, err := matchesOf(player, game).
		Where("status", "!=", models.MatchAbandoned).
		OrderByDesc("id").
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("finding the current Match: %w", err)
	}

	return &match, nil
}

// StartSoloMatch begins a Single-player Match, abandoning any that player left unfinished.
func StartSoloMatch(ctx context.Context, game games.Game, player models.MatchPlayer) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		_, err := matchesOf(player, game.ID).
			WhereEq("status", models.MatchPlaying).
			Update(ctx, db.Values{"status": models.MatchAbandoned, "ended_at": date.Now(ctx)})
		if err != nil {
			return err
		}

		return startMatch(ctx, game, nil, []models.MatchPlayer{player})
	})
	if err != nil {
		return fmt.Errorf("starting a Match: %w", err)
	}

	return nil
}

// Choose applies the choice of a seat to a Match, and records the results once it is over.
// The Match stays locked meanwhile, so that two choices can't overwrite each other.
// A choice that isn't allowed returns a [games.Refusal].
func Choose(ctx context.Context, matchID int64, seat, choice int) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		match, err := model.Query[models.Match]().WhereEq("id", matchID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if match.Status != models.MatchPlaying {
			return games.Refusal("That Match is over.")
		}

		state, err := matchState(ctx, match)
		if err != nil {
			return err
		}
		if err := state.Choose(seat, choice); err != nil {
			return err
		}

		return saveState(ctx, &match, state)
	})
	if err != nil {
		return fmt.Errorf("applying a choice: %w", err)
	}

	return nil
}

// MatchView is what the seat may see of a Match.
func MatchView(ctx context.Context, match models.Match, seat int) (any, error) {
	state, err := matchState(ctx, match)
	if err != nil {
		return nil, err
	}

	return state.View(seat), nil
}

func matchesOf(player models.MatchPlayer, game games.ID) *model.Builder[models.Match] {
	return playedBy(model.Query[models.Match]().WhereEq("game_id", game), player)
}

// playedBy narrows a query of Matches to those player was in.
func playedBy(query *model.Builder[models.Match], player models.MatchPlayer) *model.Builder[models.Match] {
	if player.UserID != nil {
		return query.WhereRelationEq("players", "user_id", *player.UserID)
	}

	return query.WhereRelationEq("players", "guest_key", *player.GuestKey)
}

// startMatch seats players in the order given, from 0. roomID is nil for a Single-player Match.
func startMatch(ctx context.Context, game games.Game, roomID *int64, players []models.MatchPlayer) error {
	seats := make([]int, len(players))
	for seat := range seats {
		seats[seat] = seat
	}

	encoded, err := json.Marshal(game.Rules.Begin(seats))
	if err != nil {
		return err
	}

	match := models.Match{
		RoomID:    roomID,
		GameID:    game.ID,
		State:     db.NewJSON[jsontext.Value](encoded),
		Status:    models.MatchPlaying,
		StartedAt: date.Now(ctx),
	}
	if err := model.Create(ctx, &match); err != nil {
		return err
	}

	for seat, player := range players {
		player.MatchID, player.Seat = match.ID, seat
		if err := model.Create(ctx, &player); err != nil {
			return err
		}
	}

	return nil
}

func matchState(ctx context.Context, match models.Match) (games.State, error) {
	game, ok := services.From(ctx).Games.Find(match.GameID)
	if !ok || game.Rules == nil {
		return nil, fmt.Errorf("no rules for the Game %q", match.GameID)
	}

	return game.Rules.Load(match.State.V)
}

func saveState(ctx context.Context, match *models.Match, state games.State) error {
	encoded, err := json.Marshal(state)
	if err != nil {
		return err
	}

	changes := db.Values{"state": db.NewJSON[jsontext.Value](encoded)}
	results := state.Results()
	if results != nil {
		changes["status"] = models.MatchFinished
		changes["ended_at"] = date.Now(ctx)
	}
	if err := model.Update(ctx, match, changes); err != nil {
		return err
	}

	for _, result := range results {
		_, err := model.Query[models.MatchPlayer]().
			WhereEq("match_id", match.ID).
			WhereEq("seat", result.Seat).
			Update(ctx, db.Values{"score": result.Score, "outcome": result.Outcome})
		if err != nil {
			return err
		}
	}

	return nil
}
