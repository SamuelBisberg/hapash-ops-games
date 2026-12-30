package hub

import (
	"slices"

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
	Room     int64        `json:"room"`
	Game     string       `json:"game"`
	Progress string       `json:"progress"`
	Players  []livePlayer `json:"players"`
	Full     bool         `json:"full"`
	// Yours is what the Player is to the Room, if they are in it or waiting to be.
	Yours models.RoomPlayerStatus `json:"yours"`
}

type livePlayer struct {
	Nickname *string `json:"nickname"`
	// Score is their points in the Match if they lead it, or their wins in the Room
	// for a Game that keeps none, and otherwise nil.
	Score *int `json:"score"`
	Leads bool `json:"leads"`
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

	return inertia.Render("Hub", inertia.Props{
		"games":    services.From(r).OfferedGames(),
		"nickname": player.Nickname,
		"live":     live,
		"results":  finished,
	})
}

func liveNow(r *web.Request, player actions.Player) ([]liveMatch, error) {
	running, err := actions.LiveNow(r)
	if err != nil {
		return nil, err
	}

	listed := []liveMatch{}
	for _, live := range running {
		game, _ := services.From(r).Games.Find(live.Match.GameID)
		entry := liveMatch{
			Room:     live.Room.ID,
			Game:     game.Name,
			Progress: live.Summary.Progress,
			Full:     len(live.Members) >= models.RoomCapacity,
		}

		place, err := actions.PlaceIn(r, live.Room, player)
		if err != nil {
			return nil, err
		}
		if place.Status == models.RoomMember || place.Status == models.RoomRequested {
			entry.Yours = place.Status
		}

		for _, seated := range live.Match.Players {
			shown := livePlayer{Nickname: seated.Nickname, Leads: slices.Contains(live.Summary.Leaders, seated.Seat)}
			switch {
			case live.Summary.RoomWins:
				shown.Score = new(live.Wins[seated.Seat])
			case shown.Leads:
				shown.Score = &live.Summary.Points
			}
			entry.Players = append(entry.Players, shown)
		}

		listed = append(listed, entry)
	}

	return listed, nil
}
