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

	"app/models"
	"app/services"
	"app/support/games"
)

// OnlySeat is the seat of the one Player of a Single-player Match.
const OnlySeat = 0

// CurrentSinglePlayerMatch returns the Single-player Match that player is at: the latest
// they haven't abandoned, or nil.
func CurrentSinglePlayerMatch(ctx context.Context, game games.ID, player Player) (*models.Match, error) {
	match, err := matchesOf(player.Identity, game).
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

// StartSinglePlayerMatch begins a Single-player Match, abandoning any that player left
// unfinished.
func StartSinglePlayerMatch(ctx context.Context, game games.Game, player Player) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		_, err := matchesOf(player.Identity, game.ID).
			WhereEq("status", models.MatchPlaying).
			Update(ctx, db.Values{"status": models.MatchAbandoned, "ended_at": date.Now(ctx)})
		if err != nil {
			return err
		}

		return startMatch(ctx, game, nil, []Player{player})
	})
	if err != nil {
		return fmt.Errorf("starting a Match: %w", err)
	}

	return nil
}

const tooLate games.Refusal = "Too late: the time ran out."

// Choose applies the choice of a seat to a Match, and records the results once it is over.
// The Match stays locked meanwhile, so that two choices can't overwrite each other.
// step is the Turn or Round the choice was made in, or nil if the Player didn't say.
// A choice that isn't allowed returns a [games.Refusal].
func Choose(ctx context.Context, matchID int64, seat, choice int, step *int) error {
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
		now := date.Now(ctx)
		// Its time can have run out since the Room was last brought up to date.
		if step != nil && *step != state.Step() || match.Deadline != nil && !now.Before(*match.Deadline) {
			return tooLate
		}
		play(&match, state, now, func() { err = state.Choose(seat, choice) })
		if err != nil {
			return err
		}

		if err := saveState(ctx, &match, state); err != nil {
			return err
		}

		switch {
		case match.RoomID != nil:
			return roomChanged(ctx, *match.RoomID)
		case state.Results() != nil:
			// The Hub pops up its result.
			return hubChanged(ctx)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("applying a choice: %w", err)
	}

	return nil
}

// MatchView is what the seat may see of a Match, and the Turn or Round it is at.
func MatchView(ctx context.Context, match models.Match, seat int) (view any, step int, err error) {
	state, err := matchState(ctx, match)
	if err != nil {
		return nil, 0, err
	}

	return state.View(seat), state.Step(), nil
}

func matchesOf(player models.Identity, game games.ID) *model.Builder[models.Match] {
	return playedBy(model.Query[models.Match]().WhereEq("game_id", game), player)
}

// playedBy narrows a query of Matches to those player was in.
func playedBy(query *model.Builder[models.Match], player models.Identity) *model.Builder[models.Match] {
	column, value := player.Column()

	return query.WhereRelationEq("players", column, value)
}

// startMatch seats players in the order given, from 0. A Room's Match takes its time
// limit and penalty. room is nil for a Single-player Match, which has neither.
func startMatch(ctx context.Context, game games.Game, room *models.Room, players []Player) error {
	seats := make([]int, len(players))
	for seat := range seats {
		seats[seat] = seat
	}

	encoded, err := json.Marshal(game.Rules.Begin(seats))
	if err != nil {
		return err
	}

	match := models.Match{
		GameID:    game.ID,
		State:     db.NewJSON[jsontext.Value](encoded),
		Status:    models.MatchPlaying,
		StartedAt: date.Now(ctx),
	}
	if room != nil {
		match.RoomID, match.TimeLimit, match.Penalty = &room.ID, &room.TimeLimit, &room.Penalty
		match.Deadline = new(match.StartedAt.Add(timeLimit(match)))
	}
	if err := model.Create(ctx, &match); err != nil {
		return err
	}

	for seat, player := range players {
		seated := player.matchPlayer()
		seated.MatchID, seated.Seat = match.ID, seat
		if err := model.Create(ctx, &seated); err != nil {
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

// saveState stores where a Match has got to, and its results once it is over.
func saveState(ctx context.Context, match *models.Match, state games.State) error {
	encoded, err := json.Marshal(state)
	if err != nil {
		return err
	}

	changes := db.Values{"state": db.NewJSON[jsontext.Value](encoded), "deadline": match.Deadline}
	results := state.Results()
	if results != nil {
		changes["status"] = models.MatchFinished
		changes["deadline"] = nil
		changes["ended_at"] = date.Now(ctx)
		hidden, err := inHiddenRoom(ctx, *match)
		if err != nil {
			return err
		}
		changes["hidden"] = hidden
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

func inHiddenRoom(ctx context.Context, match models.Match) (bool, error) {
	if match.RoomID == nil {
		return false, nil
	}

	return model.Query[models.Room]().WhereEq("id", *match.RoomID).WhereEq("hidden", true).Exists(ctx)
}
