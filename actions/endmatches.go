package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/games"
)

const HostEnds Refusal = "Only the Host can end a Match."

// EndRoomMatch abandons the running Match, so that nobody wins or loses it. A Match that
// is over already is left alone, as the Host's screen may be behind.
func EndRoomMatch(ctx context.Context, room models.Room, player Player) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, members, err := lockForHost(ctx, room, player, HostEnds)
		if err != nil {
			if _, in := player.in(members); err == HostEnds && !in {
				return NotInRoom
			}

			return err
		}

		ended, err := abandon(ctx, model.Query[models.Match]().WhereEq("room_id", locked.ID))
		if err != nil || ended == 0 {
			return err
		}

		return roomChanged(ctx, locked.ID)
	})
	if err != nil {
		return fmt.Errorf("ending a Room's Match: %w", err)
	}

	return nil
}

func EndSinglePlayerMatch(ctx context.Context, game games.ID, player Player) error {
	if _, err := abandon(ctx, matchesOf(player.Identity, game).WhereNull("room_id")); err != nil {
		return fmt.Errorf("ending a Match: %w", err)
	}

	return nil
}

func abandon(ctx context.Context, matches *model.Builder[models.Match]) (int64, error) {
	return matches.WhereEq("status", models.MatchPlaying).
		Update(ctx, db.Values{"status": models.MatchAbandoned, "deadline": nil, "ended_at": date.Now(ctx)})
}
