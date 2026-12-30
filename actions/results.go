package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// How long after a Match ends the Hub is still given its result. A browser slows the
// Hub's check in a background tab, to as seldom as every 10 minutes.
const announcedFor = 15 * time.Minute

// ResultsToAnnounce lists the Matches whose results the Hub announces, the first to end
// first, each with its Players. A Room that is hidden, or was when the Match ended,
// keeps its results to itself.
func ResultsToAnnounce(ctx context.Context) ([]models.Match, error) {
	finished, err := model.Query[models.Match]().
		WhereEq("status", models.MatchFinished).
		WhereEq("hidden", false).
		Where("ended_at", ">", date.Now(ctx).Add(-announcedFor)).
		WhereRaw("not exists (select 1 from rooms where rooms.id = matches.room_id and rooms.hidden)").
		With("players").
		OrderBy("ended_at").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing the results to announce: %w", err)
	}

	return finished, nil
}
