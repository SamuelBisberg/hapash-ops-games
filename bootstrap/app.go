package bootstrap

import (
	"context"

	"github.com/spatie/laravel-medialibrary-go"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/brand"
	"app/support/signin"
	"app/support/sockets"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,

		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services:   laravel.BuildServices(services.New),
		Packages:   []laravel.Package{medialibrary.New()},
		Searchable: []any{models.Game{}},
	}
}

func configure(cfg *config.Config, env *config.Env) {
	cfg.App.Name = brand.App.Name
	signin.Configure(cfg, env)
	sockets.Configure(cfg, env)
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)

	server, err := socketServer(r)
	if err != nil {
		return nil, err
	}

	// Before any handler, so that a Player takes their Avatar into the Rooms they join.
	avatar, err := actions.EnsureAvatar(r)
	if err != nil {
		return nil, err
	}

	return inertia.Props{
		"brand":   brand.App,
		"avatar":  avatar,
		"avatars": inertia.Once(inertia.Lazy(actions.Avatars)),
		// Settings opens over any page, and asks for these when it shows them.
		"favorite_games": inertia.Optional(func(ctx context.Context) ([]actions.FavoriteGame, error) {
			return actions.FavoriteGames(ctx, models.CurrentUser(ctx))
		}),
		"status": r.Session().Get("status"),
		"auth":   inertia.Props{"user": user, "has_password": user != nil && user.HasPassword()},
		// The browser connects only when it is told where to.
		"sockets": server,
	}, nil
}

// socketServer is where the browser hears of changes, or nil while sockets are off.
func socketServer(r *web.Request) (*sockets.Server, error) {
	if !services.From(r).Sockets {
		return nil, nil
	}

	server, err := sockets.PublicServer(config.From(r))

	return &server, err
}
