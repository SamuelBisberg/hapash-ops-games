// Package codebreakerguesses is the guesses of a Player's Code Breaker.
package codebreakerguesses

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/games"
)

type Guess struct {
	// Pegs are the colours guessed, each counting from 0.
	Pegs []int `json:"pegs"`
}

func (f *Guess) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Pegs, rule.Required, rule.Min(games.CodeLength), rule.Max(games.CodeLength)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Guess]()
	if err != nil {
		return web.Fail(err)
	}
	for _, colour := range form.Pegs {
		if colour < 0 || colour >= games.CodeColours {
			return web.Invalid("pegs", "There is no such colour.")
		}
	}

	match, err := actions.CurrentSinglePlayerMatch(r, games.CodeBreaker, actions.CurrentPlayer(r))
	if err != nil {
		return web.Fail(err)
	}
	if match == nil {
		return web.Abort(http.StatusNotFound)
	}

	err = actions.Choose(r, match.ID, actions.OnlySeat, games.CodeBreakerChoice([games.CodeLength]int(form.Pegs)), nil)

	var refusal games.Refusal
	if errors.As(err, &refusal) {
		return web.Invalid("pegs", string(refusal))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("code-breaker")
}
