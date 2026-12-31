package feature_test

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/services"
	"app/support/games"
	"app/tests"
)

// socketsSwitchedOn turns sockets on, with the credentials they need.
func socketsSwitchedOn() laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"LIVE_UPDATES":      "reverb",
		"REVERB_APP_ID":     "app-id",
		"REVERB_APP_KEY":    "app-key",
		"REVERB_APP_SECRET": "app-secret",
	})
}

// withASocketGame adds a made-up Game that requires sockets, as no real one does, to the
// catalog and to the table.
func withASocketGame(t *testing.T, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	err := db.Table("games").Insert(client.Context(), db.Values{
		"game_id": "made-up", "name": "Made Up", "description": "Made up.", "section": "multiplayer",
		"min_players": 2, "max_players": 4, "minutes": 5, "requires_sockets": true, "playable": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).Games = append(slices.Clone(games.All), games.Game{
		ID: "made-up", Name: "Made Up", Section: games.Multiplayer,
		MinPlayers: 2, MaxPlayers: 4, Minutes: 5, RequiresSockets: true, Playable: true,
	})

	return client
}

func TestAGameThatRequiresSocketsIsLeftOffWhileTheyAreOff(t *testing.T) {
	client := withASocketGame(t, seededGames(t))

	assertGames(t, client, theFiveGames)
}

func TestAGameThatRequiresSocketsIsListedWhileTheyAreOn(t *testing.T) {
	client := withASocketGame(t, seededGames(t, socketsSwitchedOn()))

	listed := client.Get("/").Prop[[]map[string]any]("games")
	if !slices.ContainsFunc(listed, func(game map[string]any) bool { return game["id"] == "made-up" }) {
		t.Errorf("want the made-up Game listed, got %v", listed)
	}
}

func TestSocketsStayOffWithoutTheirCredentialsAndTheMissingOneIsLogged(t *testing.T) {
	for _, missing := range []string{"REVERB_APP_ID", "REVERB_APP_KEY", "REVERB_APP_SECRET"} {
		t.Run(missing, func(t *testing.T) {
			logs := capturedLogs(t)
			client := withASocketGame(t, seededGames(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{missing: ""})))

			assertGames(t, client, theFiveGames)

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

// socketRoom is a running Match of a Game that requires sockets, in a Room made while
// they were on. Tic-Tac-Toe is made to require them, as no real Game does.
func socketRoom(t *testing.T) (dana, noa *laraveltest.Client, code string) {
	t.Helper()

	dana = tests.New(t, socketsSwitchedOn())
	// No socket server runs for the updates to go to.
	broadcasttest.New(dana)
	catalog := slices.Clone(games.All)
	i := slices.IndexFunc(catalog, func(g games.Game) bool { return g.ID == games.TicTacToe })
	catalog[i].RequiresSockets = true
	services.From(dana.Context()).Games = catalog
	code = createRoom(t, dana, "Dana")
	noa = dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	newMatch(t, dana, noa, code)

	return dana, noa, code
}

// switchSocketsOff is what restarting the application with them off does.
func switchSocketsOff(client *laraveltest.Client) {
	services.From(client.Context()).Sockets = false
}

const needsSockets = "This Game needs live updates, which are switched off."

func TestNoRoomOfAGameThatRequiresSocketsIsCreatedWhileTheyAreOff(t *testing.T) {
	client := withASocketGame(t, tests.New(t))

	client.From("/").Post("/rooms", url.Values{"game": {"made-up"}, "nickname": {"Dana"}}).AssertInvalid("game")

	client.AssertDatabaseCount("rooms", 0)
}

func TestARoomOfAGameThatRequiresSocketsIsNotOpenedWhileTheyAreOff(t *testing.T) {
	dana, noa, code := socketRoom(t)
	switchSocketsOff(dana)

	for _, player := range []*laraveltest.Client{dana, noa, dana.NewBrowser()} {
		assertSentToTheHub(player.Get("/rooms/"+code), needsSockets)
	}
	assertSentToTheHub(joinRoom(dana.NewBrowser(), code, "Gil"), needsSockets)
	dana.NewBrowser().From("/").Post("/room-entries", url.Values{"code": {code}}).
		AssertInvalidMessage("code", needsSockets)
	dana.AssertDatabaseCount("room_players", 2)
}

func TestSuchARoomIsNeitherListedNorAskedIntoWhileSocketsAreOff(t *testing.T) {
	dana, _, code := socketRoom(t)
	gil, liv := dana.NewBrowser(), dana.NewBrowser()
	path := liveRequestPath(t, dana, code)
	askToJoin(liv, path, "Liv").AssertValid()
	switchSocketsOff(dana)

	assertNothingLive(t, gil)
	askToJoin(gil, path, "Gil").AssertRedirect("/").AssertInvalidMessage("live", needsSockets)
	liv.Get(path).AssertRedirectToRoute("home").AssertInvalidMessage("live", needsSockets)
}

func TestSockudoHasItsOwnCredentialsAndAddress(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"LIVE_UPDATES":       "sockudo",
		"SOCKUDO_APP_ID":     "sockudo-id",
		"SOCKUDO_APP_KEY":    "sockudo-key",
		"SOCKUDO_APP_SECRET": "sockudo-secret",
		"SOCKUDO_HOST":       "sockets.example.com",
		"SOCKUDO_PORT":       "443",
		"SOCKUDO_SCHEME":     "https",
	}))

	client.Get("/").
		AssertProp("sockets", map[string]any{"key": "sockudo-key", "host": "sockets.example.com", "port": 443, "scheme": "https"}).
		AssertDontSee("sockudo-secret")
}

func TestSockudoWithoutItsCredentialsPolls(t *testing.T) {
	logs := capturedLogs(t)
	client := tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{"LIVE_UPDATES": "sockudo"}))

	client.Get("/").AssertProp("sockets", nil)

	if !strings.Contains(logs.String(), "SOCKUDO_APP_ID") {
		t.Errorf("want the log to name what is missing, got:\n%s", logs)
	}
}

func TestAnUnknownDriverPolls(t *testing.T) {
	logs := capturedLogs(t)
	client := tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{"LIVE_UPDATES": "soketi"}))

	client.Get("/").AssertProp("sockets", nil)

	if !strings.Contains(logs.String(), "driver=soketi") {
		t.Errorf("want the log to name the driver, got:\n%s", logs)
	}
}
