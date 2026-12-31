// Package memorymatches is a Player's Memory Match.
package memorymatches

import (
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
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
	match, err := actions.CurrentSinglePlayerMatch(r, games.MemoryMatch, actions.CurrentPlayer(r))
	if err != nil {
		return web.Fail(err)
	}

	var shown *CurrentMatch
	if match != nil {
		view, _, err := actions.MatchView(r, *match, actions.OnlySeat)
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

	game, err := actions.NamedGame(r, games.MemoryMatch)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: game.Name})

	return inertia.Render("MemoryMatch", inertia.Props{"game": game, "match": shown})
}

func Store(r *web.Request) *web.Response {
	game, ok := services.From(r).OfferedGames().Find(games.MemoryMatch)
	if !ok || !game.Playable {
		return web.Abort(http.StatusNotFound)
	}

	player := actions.CurrentPlayer(r)
	// A Guest is never asked for a Nickname to play alone, and an Account may have taken
	// the one they went by since...
	if player.UserID == nil && player.Nickname != "" {
		failed, err := validation.Validate(r, &player, rules.Nickname(&player.Nickname, nil))
		if err != nil {
			return web.Fail(err)
		}
		if len(failed) > 0 {
			player.Nickname = ""
		}
	}

	if err := actions.StartSinglePlayerMatch(r, game, player); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("memory-match")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.EndSinglePlayerMatch(r, games.MemoryMatch, actions.CurrentPlayer(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("memory-match")
}
