// Package signin is what social sign-in is made of: which providers are on, and the
// profile one of them gives back.
package signin

import (
	"context"
	"log/slog"
	"slices"
	"strings"

	"go.laravel.com/auth/social"
	"go.laravel.com/config"
)

// supported lists the providers in the order they are offered, each with where the
// framework looks for its credentials.
var supported = []struct {
	provider social.Provider
	client   func(*config.Social) **config.OAuthClient
}{
	{social.Google, func(s *config.Social) **config.OAuthClient { return &s.Google }},
	{social.GitHub, func(s *config.Social) **config.OAuthClient { return &s.GitHub }},
	{social.Microsoft, func(s *config.Social) **config.OAuthClient { return &s.Microsoft }},
}

// Configure hands the framework the credentials of each provider that is on, from
// the app's own SOCIAL_ variables, so a provider is on exactly when it has some.
func Configure(cfg *config.Config, env *config.Env) {
	for _, s := range supported {
		*s.client(&cfg.Social) = credentials(env, s.provider)
	}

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

	for _, s := range supported {
		if *s.client(&clients) != nil {
			on = append(on, s.provider)
		}
	}

	return on
}

func IsOn(ctx context.Context, provider social.Provider) bool {
	return slices.Contains(Providers(ctx), provider)
}
