// Package memorymatches is a Player's Memory Match.
package memorymatches

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/games"
)

// CurrentMatch is the Match as the page shows it.
type CurrentMatch struct {
	Board any `json:"board"`
	// Seconds is how long the Match has taken so far.
	Seconds  int  `json:"seconds"`
	Finished bool `json:"finished"`
}

func Show(r *web.Request) *web.Response {
	match, err := actions.CurrentSoloMatch(r, games.MemoryMatch, actions.CurrentMatchPlayer(r))
	if err != nil {
		return web.Fail(err)
	}

	var shown *CurrentMatch
	if match != nil {
		view, _, err := actions.MatchView(r, *match, 0)
		if err != nil {
			return web.Fail(err)
		}

		until := date.Now(r)
		if match.EndedAt != nil {
			until = *match.EndedAt
		}

		shown = &CurrentMatch{
			Board:    view,
			Seconds:  int(until.Sub(match.StartedAt).Seconds()),
			Finished: match.Status == models.MatchFinished,
		}
	}

	return inertia.Render("MemoryMatch", inertia.Props{"match": shown})
}

// Store starts a new Match.
func Store(r *web.Request) *web.Response {
	game, ok := services.From(r).OfferedGames().Find(games.MemoryMatch)
	if !ok || !game.Playable {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.StartSoloMatch(r, game, actions.CurrentMatchPlayer(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("memory-match")
}
