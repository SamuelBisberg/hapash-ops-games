package feature_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

// switchedOn sets the variables that turn provider on, such as "google".
func switchedOn(provider string) laraveltest.Option {
	prefix := "SOCIAL_" + strings.ToUpper(provider) + "_"

	return laraveltest.Env(map[string]string{
		prefix + "ENABLED":   "true",
		prefix + "CLIENT_ID": provider + "-id",
		prefix + "SECRET":    provider + "-secret",
	})
}

var providers = []string{"google", "github", "microsoft"}

func TestEveryProviderStartsOff(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("providers", []string{})
	client.Get("/register").AssertProp("providers", []string{})

	for _, provider := range providers {
		client.Get("/auth/" + provider + "/redirect").AssertNotFound()
		client.Get("/auth/" + provider + "/callback").AssertNotFound()
	}

	client.Get("/auth/facebook/redirect").AssertNotFound()
}

func TestAProviderThatIsOnIsOfferedAndSendsTheGuestThere(t *testing.T) {
	for provider, address := range map[string]string{
		"google":    "https://accounts.google.com/",
		"github":    "https://github.com/login/oauth/authorize",
		"microsoft": "https://login.microsoftonline.com/common/",
	} {
		t.Run(provider, func(t *testing.T) {
			client := tests.New(t, switchedOn(provider))

			client.Get("/login").AssertProp("providers", []string{provider})
			client.Get("/register").AssertProp("providers", []string{provider})

			client.Get("/auth/" + provider + "/redirect").
				AssertRedirectContains(address).
				AssertRedirectContains("client_id=" + provider + "-id")
		})
	}
}

func TestProvidersThatAreOnAreOfferedInOneOrder(t *testing.T) {
	client := tests.New(t, switchedOn("microsoft"), switchedOn("github"), switchedOn("google"))

	client.Get("/login").AssertProp("providers", providers)
}

func TestTheMicrosoftTenantCanBeChosen(t *testing.T) {
	client := tests.New(t, switchedOn("microsoft"), laraveltest.Env(map[string]string{"SOCIAL_MICROSOFT_TENANT": "contoso"}))

	client.Get("/auth/microsoft/redirect").AssertRedirectContains("https://login.microsoftonline.com/contoso/")
}

// capturedLogs collects what the app logs while it boots. Call it before tests.New.
func capturedLogs(t *testing.T) *bytes.Buffer {
	var logs bytes.Buffer

	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	return &logs
}

func TestAProviderEnabledWithoutItsCredentialsStaysOffAndIsNamedInTheLog(t *testing.T) {
	for name, test := range map[string]struct {
		missing []string
		set     map[string]string
	}{
		"no client ID": {[]string{"SOCIAL_GITHUB_CLIENT_ID"}, map[string]string{"SOCIAL_GITHUB_SECRET": "secret"}},
		"no secret":    {[]string{"SOCIAL_GITHUB_SECRET"}, map[string]string{"SOCIAL_GITHUB_CLIENT_ID": "id"}},
		"neither":      {[]string{"SOCIAL_GITHUB_CLIENT_ID", "SOCIAL_GITHUB_SECRET"}, map[string]string{}},
	} {
		t.Run(name, func(t *testing.T) {
			logs := capturedLogs(t)
			test.set["SOCIAL_GITHUB_ENABLED"] = "true"
			client := tests.New(t, laraveltest.Env(test.set))

			client.Get("/login").AssertProp("providers", []string{})
			client.Get("/auth/github/redirect").AssertNotFound()
			client.Get("/auth/github/callback").AssertNotFound()

			for _, variable := range test.missing {
				if !strings.Contains(logs.String(), variable) {
					t.Errorf("want the log to name %s, got:\n%s", variable, logs)
				}
			}
		})
	}
}

func TestAProviderThatIsOffIsNotWarnedAbout(t *testing.T) {
	logs := capturedLogs(t)
	client := tests.New(t, laraveltest.Env(map[string]string{"SOCIAL_GITHUB_CLIENT_ID": "id"}))

	client.Get("/auth/github/redirect").AssertNotFound()

	if strings.Contains(logs.String(), "SOCIAL_") {
		t.Errorf("want no warning, got:\n%s", logs)
	}
}
