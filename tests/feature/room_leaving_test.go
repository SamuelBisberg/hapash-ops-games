package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

// playerPath is where the Player with this Nickname is in the Lobby that viewer sees.
func playerPath(t *testing.T, viewer *laraveltest.Client, code, nickname string) string {
	t.Helper()

	for _, player := range viewer.Get("/rooms/" + code).Prop[[]struct {
		ID       int64  `json:"id"`
		Nickname string `json:"nickname"`
	}]("room.players") {
		if player.Nickname == nickname {
			return "/rooms/" + code + "/players/" + strconv.FormatInt(player.ID, 10)
		}
	}
	t.Fatalf("%q is not in the Lobby", nickname)

	return ""
}

// leave sends what the Leave button does.
func leave(t *testing.T, player *laraveltest.Client, code, nickname string) *webtest.Response {
	t.Helper()

	return player.Delete(playerPath(t, player, code, nickname))
}

func TestLeavingTakesAPlayerOutOfTheRoom(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")

	leave(t, noa, code, "Noa").AssertRedirectToRoute("home")

	assertLobby(t, client, code, "Dana host you")
	noa.Get("/rooms/" + code).AssertInertia("rooms/Join")
}

func TestWhenTheHostLeavesThePlayerLongestInTheRoomTakesOver(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa, gil := client.NewBrowser(), client.NewBrowser()
	joinRoom(noa, code, "Noa")
	joinRoom(gil, code, "Gil")

	leave(t, client, code, "Dana")

	assertLobby(t, noa, code, "Noa host you", "Gil")
}

func TestAPlayerWhoComesBackIsTheNewestInTheRoom(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa, gil := client.NewBrowser(), client.NewBrowser()
	joinRoom(noa, code, "Noa")
	joinRoom(gil, code, "Gil")
	leave(t, noa, code, "Noa")
	client.Travel(time.Second)

	joinRoom(noa, code, "Noam").AssertValid().AssertInertia("rooms/Show")
	assertLobby(t, client, code, "Dana host you", "Gil", "Noam")

	leave(t, client, code, "Dana")
	assertLobby(t, noa, code, "Gil host", "Noam you")
	client.AssertDatabaseCount("room_players", 3)
}

func TestAPlayerWhoComesBackIsNotReady(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	setReady(noa, code)
	leave(t, noa, code, "Noa")

	joinRoom(noa, code, "Noa").AssertValid()

	assertReady(t, dana, code)
}

func TestTheFirstPlayerIntoAnEmptiedRoomIsItsHost(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	leave(t, client, code, "Dana")
	noa := client.NewBrowser()

	joinRoom(noa, code, "Noa")

	assertLobby(t, noa, code, "Noa host you")
}
