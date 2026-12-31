// Package favorites adds and removes an Account's Favorites.
package favorites

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/games"
)

func Store(r *web.Request) *web.Response {
	found, err := actions.AddFavorite(r, models.CurrentUser(r), games.ID(r.PathValue("game")))
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abort(http.StatusNotFound)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RemoveFavorite(r, models.CurrentUser(r), games.ID(r.PathValue("game"))); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
