package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const roomClosed = "This Room is closed."

// checkInFor moves the clock on a minute at a time while the Players' Lobbies are open.
func checkInFor(client *laraveltest.Client, minutes int, code string, players ...*laraveltest.Client) {
	for range minutes {
		client.Travel(time.Minute)
		for _, player := range players {
			player.Get("/rooms/" + code)
		}
	}
}

func TestARoomWhereNoPlayerDoesAnythingForAnHourCloses(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	checkInFor(client, 59, code, client)
	assertLobby(t, client, code, "Dana host you")

	client.Travel(time.Minute)

	assertSentToTheHub(client.Get("/rooms/"+code), roomClosed)
	assertSentToTheHub(joinRoom(client.NewBrowser(), code, "Noa"), roomClosed)
	typeCode(client.NewBrowser(), code).AssertInvalidMessage("code", roomClosed)
}

func TestARoomEveryoneHasAbandonedClosesAfterAnHour(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	client.Travel(time.Hour)

	assertSentToTheHub(client.NewBrowser().Get("/rooms/"+code), roomClosed)
}

func TestWhatAPlayerDoesKeepsTheRoomOpen(t *testing.T) {
	for name, act := range map[string]func(t *testing.T, host, noa *laraveltest.Client, code string){
		"a Player joins": func(t *testing.T, host, noa *laraveltest.Client, code string) {
			joinRoom(host.NewBrowser(), code, "Gil")
		},
		"a Player leaves": func(t *testing.T, host, noa *laraveltest.Client, code string) {
			leave(t, noa, code, "Noa")
		},
		"the Host removes a Player": func(t *testing.T, host, noa *laraveltest.Client, code string) {
			host.Delete(playerPath(t, host, code, "Noa"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			code := createRoom(t, client, "Dana")
			noa := client.NewBrowser()
			joinRoom(noa, code, "Noa")

			checkInFor(client, 50, code, client, noa)
			act(t, client, noa, code)
			checkInFor(client, 59, code, client)

			client.Get("/rooms/" + code).AssertInertia("rooms/Show")
			checkInFor(client, 1, code)
			assertSentToTheHub(client.Get("/rooms/"+code), roomClosed)
		})
	}
}
