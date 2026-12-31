// Package memoryflips turns cards over in a Player's Memory Match.
package memoryflips

import (
	"errors"
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/games"
)

type Flip struct {
	// Card counts from 0, so it is a pointer, to tell the first card from none.
	Card *int `json:"card"`
}

func (f *Flip) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Card, rule.Required))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Flip]()
	if err != nil {
		return web.Fail(err)
	}

	match, err := actions.CurrentSinglePlayerMatch(r, games.MemoryMatch, actions.CurrentPlayer(r))
	if err != nil {
		return web.Fail(err)
	}
	if match == nil {
		return web.Abort(http.StatusNotFound)
	}

	err = actions.Choose(r, match.ID, actions.OnlySeat, *form.Card, nil)

	var refusal games.Refusal
	if errors.As(err, &refusal) {
		return web.Invalid("card", string(refusal))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("memory-match")
}
