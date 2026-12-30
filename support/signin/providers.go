// Package signin is social sign-in: which providers are on, and what becomes of
// the profile one of them gives back.
package signin

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/config"
)

// Configure hands the framework the credentials of each provider that is on, from
// the app's own SOCIAL_ variables, so a provider is on exactly when it has some.
func Configure(cfg *config.Config, env *config.Env) {
	cfg.Social.Google = credentials(env, social.Google)
	cfg.Social.GitHub = credentials(env, social.GitHub)
	cfg.Social.Microsoft = credentials(env, social.Microsoft)
	cfg.Social.MicrosoftTenant = env.String("SOCIAL_MICROSOFT_TENANT", "common")
}

func credentials(env *config.Env, provider social.Provider) *config.OAuthClient {
	prefix := "SOCIAL_" + strings.ToUpper(string(provider)) + "_"

	if !env.Bool(prefix + "ENABLED") {
		return nil
	}

	id, secret := env.String(prefix+"CLIENT_ID"), env.String(prefix+"SECRET")

	var missing []string
	if id == "" {
		missing = append(missing, prefix+"CLIENT_ID")
	}
	if secret == "" {
		missing = append(missing, prefix+"SECRET")
	}
	if len(missing) > 0 {
		slog.Warn("A social provider is enabled but stays off, as it has no credentials.",
			"provider", provider, "missing", strings.Join(missing, ", "))

		return nil
	}

	return &config.OAuthClient{ClientID: id, ClientSecret: secret}
}

// Providers returns the providers that are on, in the order they are offered.
func Providers(ctx context.Context) []social.Provider {
	clients := config.From(ctx).Social
	on := []social.Provider{}

	if clients.Google != nil {
		on = append(on, social.Google)
	}
	if clients.GitHub != nil {
		on = append(on, social.GitHub)
	}
	if clients.Microsoft != nil {
		on = append(on, social.Microsoft)
	}

	return on
}

func On(ctx context.Context, provider social.Provider) bool {
	return slices.Contains(Providers(ctx), provider)
}
