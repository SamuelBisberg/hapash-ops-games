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
	type room = func(t *testing.T, host, noa *laraveltest.Client, code string)

	for name, attempt := range map[string]struct{ before, act room }{
		"a Player joins": {act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
			joinRoom(host.NewBrowser(), code, "Gil").AssertValid()
		}},
		"a Player leaves": {act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
			leave(t, noa, code, "Noa").AssertValid()
		}},
		"the Host removes a Player": {act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
			host.Delete(playerPath(t, host, code, "Noa")).AssertValid()
		}},
		"a Player gets ready": {act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
			setReady(noa, code).AssertValid()
		}},
		"a Player is no longer ready": {
			before: func(t *testing.T, host, noa *laraveltest.Client, code string) { setReady(noa, code) },
			act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
				unsetReady(noa, code).AssertValid()
			},
		},
		"the Host starts a Match": {
			before: func(t *testing.T, host, noa *laraveltest.Client, code string) { setReady(noa, code) },
			act: func(t *testing.T, host, noa *laraveltest.Client, code string) {
				start(host, code).AssertValid()
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			code := createRoom(t, client, "Dana")
			noa := client.NewBrowser()
			joinRoom(noa, code, "Noa")
			if attempt.before != nil {
				attempt.before(t, client, noa, code)
			}

			checkInFor(client, 50, code, client, noa)
			attempt.act(t, client, noa, code)
			checkInFor(client, 59, code, client)

			client.Get("/rooms/" + code).AssertInertia("rooms/Show")
			checkInFor(client, 1, code)
			assertSentToTheHub(client.Get("/rooms/"+code), roomClosed)
		})
	}
}

// No Match lasts long enough to set a choice apart from its start by minutes, so this
// looks at the seconds between them.
func TestAChoiceKeepsTheRoomOpen(t *testing.T) {
	dana, noa, code := timedRoom(t, 60, "lose")
	first, _ := newMatch(t, dana, noa, code)
	dana.Travel(50 * time.Second)
	take(first, code, 4).AssertValid()

	// An hour and 20 seconds after the start, but not yet an hour after the choice.
	checkInFor(dana, 59, code, dana)
	dana.Travel(30 * time.Second)
	dana.Get("/rooms/" + code).AssertInertia("rooms/Show")

	dana.Travel(time.Minute)
	assertSentToTheHub(dana.Get("/rooms/"+code), roomClosed)
}
