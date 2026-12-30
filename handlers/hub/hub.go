package hub

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Hub", inertia.Props{"games": services.From(r).OfferedGames()})
}
