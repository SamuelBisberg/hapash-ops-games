package hub

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

// liveMatch is a Match on the Live Now list. Anyone at all is sent it, so it holds
// nothing that only those in its Room may see, its code above all.
type liveMatch struct {
	// Room is the Room's ID, which asking to join it goes by.
	Room     int64                   `json:"room"`
	Game     string                  `json:"game"`
	Progress string                  `json:"progress"`
	Players  []livePlayer            `json:"players"`
	Full     bool                    `json:"full"`
	Yours    models.RoomPlayerStatus `json:"yours"`
}

type livePlayer struct {
	Nickname *string `json:"nickname"`
	Score    *int    `json:"score"`
	Leads    bool    `json:"leads"`
}

func Show(r *web.Request) *web.Response {
	player := actions.CurrentPlayer(r)

	live, err := liveNow(r, player)
	if err != nil {
		return web.Fail(err)
	}

	// After the live list, which brings Rooms up to date and so can finish Matches.
	finished, err := results(r)
	if err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[actions.HubQuery]()
	if err != nil {
		return web.Fail(err)
	}
	query = query.Normalized(models.CurrentUser(r) != nil)

	favorites, err := actions.Favorites(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Hub", inertia.Props{
		// A page fetched again, to fill the gap a removed Favorite leaves, adds only what is new.
		"games": inertia.Scroll(func(ctx context.Context) (any, error) {
			return actions.HubGames(ctx, query, favorites, r.Page(actions.HubPageSize))
		}).MatchOn("data.id"),
		"query":     query,
		"favorites": favorites,
		"nickname":  player.Nickname,
		"live":      live,
		"results":   finished,
	})
}

func liveNow(r *web.Request, player actions.Player) ([]liveMatch, error) {
	running, err := actions.LiveNow(r, player)
	if err != nil {
		return nil, err
	}

	catalog, err := actions.AsNamed(r, services.From(r).Games)
	if err != nil {
		return nil, err
	}

	listed := []liveMatch{}
	for _, live := range running {
		game, _ := catalog.Find(live.Match.GameID)
		entry := liveMatch{
			Room:     live.Room.ID,
			Game:     game.Name,
			Progress: live.Summary.Progress,
			Full:     live.Full(),
			Yours:    live.Yours,
		}
		for _, seated := range live.Match.Players {
			entry.Players = append(entry.Players, livePlayer{
				Nickname: seated.Nickname,
				Score:    live.Score(seated.Seat),
				Leads:    live.Leads(seated.Seat),
			})
		}

		listed = append(listed, entry)
	}

	return listed, nil
}
