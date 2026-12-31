// Package singleplayermatches is a Player's Match of a Single-player Game.
package singleplayermatches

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
	// ID tells a screen that this is another Match, so that it starts afresh.
	ID    int64 `json:"id"`
	Board any   `json:"board"`
	// Seconds is how long the Match has taken so far.
	Seconds  int  `json:"seconds"`
	Finished bool `json:"finished"`
}

// Matches serves one Game, whose ID also names the route of its page.
type Matches struct {
	Game games.ID
	// Page is the Inertia page that plays the Game.
	Page string
}

func (m Matches) Show(r *web.Request) *web.Response {
	match, err := actions.CurrentSinglePlayerMatch(r, m.Game, actions.CurrentPlayer(r))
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
			ID:       match.ID,
			Board:    view,
			Seconds:  int(until.Sub(match.StartedAt).Seconds()),
			Finished: match.Status == models.MatchFinished,
		}
	}

	game, err := actions.NamedGame(r, m.Game)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: game.Name})

	return inertia.Render(m.Page, inertia.Props{"game": game, "match": shown})
}

func (m Matches) Store(r *web.Request) *web.Response {
	game, ok := services.From(r).OfferedGames().Find(m.Game)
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

	return web.RedirectRoute(string(m.Game))
}

func (m Matches) Destroy(r *web.Request) *web.Response {
	if err := actions.EndSinglePlayerMatch(r, m.Game, actions.CurrentPlayer(r)); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute(string(m.Game))
}
