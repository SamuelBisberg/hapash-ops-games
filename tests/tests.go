package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",

			// Sockets start off, whatever the developer's .env says...
			"LIVE_UPDATES":       "polling",
			"REVERB_APP_ID":      "",
			"REVERB_APP_KEY":     "",
			"REVERB_APP_SECRET":  "",
			"SOCKUDO_APP_ID":     "",
			"SOCKUDO_APP_KEY":    "",
			"SOCKUDO_APP_SECRET": "",

			// Every social provider starts off, whatever the developer's .env says...
			"SOCIAL_GOOGLE_ENABLED":      "false",
			"SOCIAL_GOOGLE_CLIENT_ID":    "",
			"SOCIAL_GOOGLE_SECRET":       "",
			"SOCIAL_GITHUB_ENABLED":      "false",
			"SOCIAL_GITHUB_CLIENT_ID":    "",
			"SOCIAL_GITHUB_SECRET":       "",
			"SOCIAL_MICROSOFT_ENABLED":   "false",
			"SOCIAL_MICROSOFT_CLIENT_ID": "",
			"SOCIAL_MICROSOFT_SECRET":    "",
			"SOCIAL_MICROSOFT_TENANT":    "",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	// The clock stands still until a test moves it, as a machine's own clock may step
	// backwards and reorder what happened...
	return laraveltest.New(t, bootstrap.Options(), with...).Freeze()
}
