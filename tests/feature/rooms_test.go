package feature_test

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// createRoom has a Guest create a Tic-Tac-Toe Room and returns its code. It stops the
// clock, so that Players who follow are ordered as they join: a test moves it on with
// Travel. A machine's own clock can step back between two of them.
func createRoom(t *testing.T, host *laraveltest.Client, nickname string) string {
	t.Helper()

	return host.Freeze().Post("/rooms", url.Values{"game": {"tic-tac-toe"}, "nickname": {nickname}}).
		AssertValid().
		AssertInertia("rooms/Show").
		Prop[string]("room.code")
}

// lobbyPlayers is the Lobby's list, without the ids: each entry is the Nickname,
// followed by "host" and "you" where they apply.
func lobbyPlayers(t *testing.T, page *webtest.Response) []string {
	t.Helper()

	var listed []string
	for _, player := range page.Prop[[]struct {
		Nickname string `json:"nickname"`
		Host     bool   `json:"host"`
		You      bool   `json:"you"`
	}]("room.players") {
		entry := player.Nickname
		if player.Host {
			entry += " host"
		}
		if player.You {
			entry += " you"
		}
		listed = append(listed, entry)
	}

	return listed
}

func assertLobby(t *testing.T, player *laraveltest.Client, code string, want ...string) {
	t.Helper()

	page := player.Get("/rooms/" + code)
	page.AssertInertia("rooms/Show")
	if got := lobbyPlayers(t, page); !slices.Equal(got, want) {
		t.Errorf("want the Lobby to list %q, got %q", want, got)
	}
}

// joinRoom sends what the join page does.
func joinRoom(player *laraveltest.Client, code, nickname string) *webtest.Response {
	return player.Post("/rooms/"+code+"/players", url.Values{"nickname": {nickname}})
}

func TestAGuestCreatesARoomAndIsItsHost(t *testing.T) {
	client := tests.New(t)

	code := createRoom(t, client, "Dana")

	client.Get("/rooms/"+code).
		AssertInertia("rooms/Show").
		AssertProp("room.code", code).
		AssertProp("room.link", "http://example.com/rooms/"+code).
		AssertProp("room.game.name", "Tic-Tac-Toe").
		AssertProp("room.capacity", 15)

	assertLobby(t, client, code, "Dana host you")
}

func TestAnAccountCreatesARoomUnderItsOwnNickname(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	host := client.ActingAs(&user)

	code := createRoom(t, host, "Somebody Else")

	assertLobby(t, host, code, "Dana host you")
}

func TestARoomCodeIsFiveCharactersWithoutLookAlikes(t *testing.T) {
	client := tests.New(t)
	wellFormed := regexp.MustCompile(`^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}$`)

	for range 20 {
		if code := createRoom(t, client, "Dana"); !wellFormed.MatchString(code) {
			t.Errorf("want five characters without look-alikes, got %q", code)
		}
	}
}

// typeCode sends what the code field on the Hub does.
func typeCode(player *laraveltest.Client, code string) *webtest.Response {
	return player.From("/").Post("/room-entries", url.Values{"code": {code}})
}

func TestAGuestJoinsByLinkAfterGivingANickname(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()

	noa.Get("/rooms/"+code).
		AssertInertia("rooms/Join").
		AssertProp("code", code).
		AssertProp("game.name", "Tic-Tac-Toe").
		AssertProp("nickname", "")

	joinRoom(noa, code, "Noa").AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, noa, code, "Dana host", "Noa you")
	assertLobby(t, client, code, "Dana host you", "Noa")
}

func TestAnAccountJoinsUnderItsOwnNickname(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Noa" })
	noa := client.NewBrowser().ActingAs(&user)

	noa.Get("/rooms/"+code).AssertInertia("rooms/Join").AssertProp("nickname", "Noa")
	noa.Post("/rooms/"+code+"/players", url.Values{}).AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, client, code, "Dana host you", "Noa")
}

func TestAGuestsNicknameIsRememberedForTheSession(t *testing.T) {
	client := tests.New(t)
	noa := client.NewBrowser()
	joinRoom(noa, createRoom(t, client, "Dana"), "Noa")

	noa.Get("/").AssertProp("nickname", "Noa")
	noa.Get("/rooms/"+createRoom(t, client, "Gil")).AssertInertia("rooms/Join").AssertProp("nickname", "Noa")
}

func TestARefreshPutsAPlayerBackWithoutJoiningTwice(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")

	joinRoom(noa, code, "Noa").AssertValid()
	joinRoom(noa, code, "Another Name").AssertValid()

	assertLobby(t, noa, code, "Dana host", "Noa you")
	assertLobby(t, client, code, "Dana host you", "Noa")
}

func TestAnAccountIsInItsRoomFromAnyBrowser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Dana" })
	code := createRoom(t, client.ActingAs(&user), "")

	assertLobby(t, client.NewBrowser().ActingAs(&user), code, "Dana host you")
}

func TestTheLobbyCanBeFetchedOnItsOwn(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	page := client.Get("/rooms/" + code)

	joinRoom(client.NewBrowser(), code, "Noa")

	poll := page.ReloadOnly("room")
	if got := lobbyPlayers(t, poll); !slices.Equal(got, []string{"Dana host you", "Noa"}) {
		t.Errorf("want the poll to list both Players, got %q", got)
	}
}

func TestAnAccountJoinsStraightAwayByTypingTheCodeInAnyCase(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Noa" })
	noa := client.NewBrowser().ActingAs(&user)

	typeCode(noa, " "+strings.ToLower(code)+" ").AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, client, code, "Dana host you", "Noa")
}

func TestAGuestWhoTypesACodeIsAskedForANickname(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	typeCode(client.NewBrowser(), strings.ToLower(code)).
		AssertValid().
		AssertInertia("rooms/Join").
		AssertProp("code", code)

	assertLobby(t, client, code, "Dana host you")
}

func TestAGuestWithARememberedNicknameJoinsStraightAwayByTypingTheCode(t *testing.T) {
	client := tests.New(t)
	noa := client.NewBrowser()
	joinRoom(noa, createRoom(t, client, "Dana"), "Noa")
	code := createRoom(t, client.NewBrowser(), "Gil")

	typeCode(noa, code).AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, noa, code, "Gil host", "Noa you")
}

func TestTypingTheCodeOfTheRoomAPlayerIsInTakesThemBack(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	typeCode(client, code).AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, client, code, "Dana host you")
}

func TestALinkWorksInAnyCase(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	client.NewBrowser().Get("/rooms/"+strings.ToLower(code)).
		AssertInertia("rooms/Join").
		AssertProp("code", code)
}
