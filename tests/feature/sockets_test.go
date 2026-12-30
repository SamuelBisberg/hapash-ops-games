package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/support/games"
	"app/tests"
)

// socketsSwitchedOn turns sockets on, with the credentials they need.
func socketsSwitchedOn() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"SOCKETS_ENABLED":   "true",
		"REVERB_APP_ID":     "app-id",
		"REVERB_APP_KEY":    "app-key",
		"REVERB_APP_SECRET": "app-secret",
	})
}

// withASocketGame adds a made-up Game that requires sockets, as no real one does.
func withASocketGame(client *laraveltest.Client) *laraveltest.Client {
	services.From(client.Context()).Games = append(slices.Clone(games.All), games.Game{
		ID: "made-up", Name: "Made Up", Section: games.Multiplayer,
		MinPlayers: 2, MaxPlayers: 4, Minutes: 5, RequiresSockets: true, Playable: true,
	})

	return client
}

var theMadeUpGame = listed("made-up", "Made Up", "multiplayer", 2, 4, 5, true)

func TestAGameThatRequiresSocketsIsLeftOffWhileTheyAreOff(t *testing.T) {
	client := withASocketGame(tests.New(t))

	client.Get("/").AssertProp("games", theFiveGames)
}

func TestAGameThatRequiresSocketsIsListedWhileTheyAreOn(t *testing.T) {
	client := withASocketGame(tests.New(t, socketsSwitchedOn()))

	client.Get("/").AssertProp("games", append(slices.Clone(theFiveGames), theMadeUpGame))
}

func TestSocketsStayOffWithoutTheirCredentialsAndTheMissingOneIsLogged(t *testing.T) {
	for _, missing := range []string{"REVERB_APP_ID", "REVERB_APP_KEY", "REVERB_APP_SECRET"} {
		t.Run(missing, func(t *testing.T) {
			logs := capturedLogs(t)
			client := withASocketGame(tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{missing: ""})))

			client.Get("/").AssertProp("games", theFiveGames)

			if !strings.Contains(logs.String(), "missing="+missing) {
				t.Errorf("want the log to name %s, got:\n%s", missing, logs)
			}
		})
	}
}

func TestSocketsThatAreOffAreNotWarnedAbout(t *testing.T) {
	logs := capturedLogs(t)
	client := tests.New(t)

	client.Get("/").AssertOK()

	if strings.Contains(logs.String(), "REVERB_") {
		t.Errorf("want no warning, got:\n%s", logs)
	}
}
