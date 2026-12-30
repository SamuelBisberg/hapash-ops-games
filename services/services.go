package services

import (
	"context"
	"log/slog"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/games"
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
		Sockets: sockets(env),
	}
}

// sockets reports whether SOCKETS_ENABLED is on and the Reverb credentials it needs are set.
func sockets(env *config.Env) bool {
	if !env.Bool("SOCKETS_ENABLED") {
		return false
	}

	var missing []string
	for _, variable := range []string{"REVERB_APP_ID", "REVERB_APP_KEY", "REVERB_APP_SECRET"} {
		if env.String(variable) == "" {
			missing = append(missing, variable)
		}
	}
	if len(missing) > 0 {
		slog.Warn("Sockets are enabled but stay off, as they have no credentials.",
			"missing", strings.Join(missing, ", "))

		return false
	}

	return true
}

// OfferedGames returns the Games that can be played as the application is set up.
func (s *Services) OfferedGames() games.Catalog {
	return s.Games.Offered(s.Sockets)
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
