package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const noSuchRoom = "There is no Room with this code."

// assertSentToTheHub checks that the Player landed on the Hub and was told why.
func assertSentToTheHub(response *webtest.Response, message string) {
	response.AssertRedirectToRoute("home").AssertInvalidMessage("code", message)
}

// roomWithCode finds the Room a test has created.
func roomWithCode(t *testing.T, client *laraveltest.Client, code string) models.Room {
	t.Helper()

	room, err := model.Query[models.Room]().WhereEq("code", code).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return room
}

func closedRoom(client *laraveltest.Client, code string) {
	client.Create(factories.Room, func(room *models.Room) {
		room.Code = code
		room.ClosedAt = new(date.Now(client.Context()))
	})
}

// fill adds Guests to a Room until it holds this many Players.
func fill(t *testing.T, client *laraveltest.Client, code string, players int) {
	t.Helper()

	room := roomWithCode(t, client, code)
	client.CreateMany(players-1, factories.RoomPlayer, func(player *models.RoomPlayer) { player.RoomID = room.ID })
}

func TestAGuestCannotUseAnAccountsNickname(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	client.Create(factories.User, func(u *models.User) { u.Name = "Noa" })

	joinRoom(client.NewBrowser().From("/rooms/"+code), code, "nOA").
		AssertInvalidMessage("nickname", "This Nickname is taken.")
	client.NewBrowser().From("/").Post("/rooms", url.Values{"game": {"tic-tac-toe"}, "nickname": {"NOA"}}).
		AssertInvalidMessage("nickname", "This Nickname is taken.")

	client.AssertDatabaseCount("rooms", 1)
	assertLobby(t, client, code, "Dana host you")
}

func TestNoTwoPlayersInARoomShareANickname(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	joinRoom(client.NewBrowser().From("/rooms/"+code), code, "dANA").
		AssertInvalidMessage("nickname", "Someone in this Room already has this Nickname.")

	assertLobby(t, client, code, "Dana host you")
}

func TestARememberedNicknameAlreadyInTheRoomHasToBeChanged(t *testing.T) {
	client := tests.New(t)
	noa := client.NewBrowser()
	joinRoom(noa, createRoom(t, client, "Dana"), "Noa")
	code := createRoom(t, client.NewBrowser(), "NOA")

	typeCode(noa, code).
		AssertInertia("rooms/Join").
		AssertProp("errors.nickname", "Someone in this Room already has this Nickname.")
}

func TestARememberedNicknameThatAnAccountHasTakenSinceHasToBeChanged(t *testing.T) {
	client := tests.New(t)
	noa := client.NewBrowser()
	joinRoom(noa, createRoom(t, client, "Dana"), "Noa")
	client.Create(factories.User, func(u *models.User) { u.Name = "Noa" })
	code := createRoom(t, client.NewBrowser(), "Gil")

	typeCode(noa, code).
		AssertInertia("rooms/Join").
		AssertProp("errors.nickname", "This Nickname is taken.")

	client.AssertDatabaseCount("room_players", 3)
}

func TestAGuestsNicknameIsTwoToTwentyFourCharacters(t *testing.T) {
	for name, nickname := range map[string]string{
		"missing":                "",
		"only spaces":            "   ",
		"one character":          "D",
		"twenty-five characters": strings.Repeat("a", 25),
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			code := createRoom(t, client, "Dana")

			joinRoom(client.NewBrowser().From("/rooms/"+code), code, nickname).AssertInvalid("nickname")
			client.NewBrowser().From("/").
				Post("/rooms", url.Values{"game": {"tic-tac-toe"}, "nickname": {nickname}}).
				AssertInvalid("nickname")

			client.AssertDatabaseCount("room_players", 1)
		})
	}
}

func TestAWrongCodeSaysSo(t *testing.T) {
	client := tests.New(t)

	typeCode(client, "ZZZZZ").AssertRedirect("/").AssertInvalidMessage("code", noSuchRoom)
	assertSentToTheHub(client.Get("/rooms/ZZZZZ"), noSuchRoom)
	assertSentToTheHub(joinRoom(client, "ZZZZZ", "Noa"), noSuchRoom)
}

func TestAClosedRoomSaysSo(t *testing.T) {
	client := tests.New(t)
	closedRoom(client, "ABCDE")

	typeCode(client, "abcde").AssertInvalidMessage("code", "This Room is closed.")
	assertSentToTheHub(client.Get("/rooms/ABCDE"), "This Room is closed.")
	assertSentToTheHub(joinRoom(client, "ABCDE", "Noa"), "This Room is closed.")

	client.AssertDatabaseCount("room_players", 0)
}

func TestARoomThatClosesPutsItsPlayersOnTheHub(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	room := roomWithCode(t, client, code)
	if err := model.Update(client.Context(), &room, db.Values{"closed_at": date.Now(client.Context())}); err != nil {
		t.Fatal(err)
	}

	assertSentToTheHub(client.Get("/rooms/"+code), "This Room is closed.")
}

func TestAClosedRoomsCodeCanBeUsedAgain(t *testing.T) {
	client := tests.New(t)
	closedRoom(client, "ABCDE")
	client.Create(factories.Room, func(room *models.Room) { room.Code = "ABCDE" })

	client.Get("/rooms/ABCDE").AssertInertia("rooms/Join")
}

func TestTwoOpenRoomsCannotShareACode(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Room, func(room *models.Room) { room.Code = "ABCDE" })

	_, err := factories.Room.Create(client.Context(), func(room *models.Room) { room.Code = "ABCDE" })

	if !db.IsUniqueViolation(err) {
		t.Fatalf("want a unique violation, got %v", err)
	}
}

func TestARoomHoldsFifteenPlayers(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	fill(t, client, code, 14)
	last := client.NewBrowser()

	joinRoom(last, code, "Noa").AssertValid().AssertInertia("rooms/Show")

	late := client.NewBrowser()
	const full = "This Room is full."
	// A Guest with no Nickname yet is sent to the Room, which turns them away...
	typeCode(late, code).AssertRedirectToRoute("rooms.show", code)
	assertSentToTheHub(late.Get("/rooms/"+code), full)
	assertSentToTheHub(joinRoom(late, code, "Gil"), full)
	client.AssertDatabaseCount("room_players", 15)

	// Those already in it still get back in...
	last.Get("/rooms/" + code).AssertInertia("rooms/Show")
}

func TestOnlyAPlayableMultiplayerGameThatIsOfferedGetsARoom(t *testing.T) {
	for _, game := range []string{"", "made-up", "memory-match", "chess", "nothing"} {
		t.Run(game, func(t *testing.T) {
			client := withASocketGame(t, tests.New(t))

			client.From("/").Post("/rooms", url.Values{"game": {game}, "nickname": {"Dana"}}).
				AssertInvalid("game")

			client.AssertDatabaseCount("rooms", 0)
		})
	}
}
