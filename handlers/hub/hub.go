package hub

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Hub", inertia.Props{
		"games":    services.From(r).OfferedGames(),
		"nickname": actions.CurrentPlayer(r).Nickname,
	})
}
