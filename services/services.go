package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/games"
	"app/support/sockets"
)

type Services struct {
	// Games is every Game, including those OfferedGames leaves out.
	Games games.Catalog
	// Sockets reports whether screens are updated over sockets, rather than by polling.
	Sockets bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Games:   games.All,
		Sockets: sockets.Chosen(env) != sockets.Polling,
	}
}

// OfferedGames returns the Games that can be played as the application is set up.
func (s *Services) OfferedGames() games.Catalog {
	return s.Games.Offered(s.Sockets)
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
