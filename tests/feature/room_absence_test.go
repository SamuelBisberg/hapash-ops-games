package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

func TestAPlayerWhoseBrowserStopsCheckingInForTwoMinutesIsGone(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")

	client.Travel(time.Minute + 50*time.Second)
	assertLobby(t, client, code, "Dana host you", "Noa")

	client.Travel(20 * time.Second)
	assertLobby(t, client, code, "Dana host you")
	noa.Get("/rooms/" + code).AssertInertia("rooms/Join")
}

// A browser slows a background tab's timers to as little as once a minute.
func TestPlayersWhoseBrowsersCheckInOnceAMinuteStay(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")
	hosts, noas := client.Get("/rooms/"+code), noa.Get("/rooms/"+code)

	for range 5 {
		client.Travel(time.Minute)
		hosts.ReloadOnly("room")
		noas.ReloadOnly("room")
	}

	assertLobby(t, client, code, "Dana host you", "Noa")
}

func TestASilentHostIsFollowedByThePlayerLongestInTheRoom(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")

	client.Travel(time.Minute)
	noa.Get("/rooms/" + code)
	client.Travel(time.Minute + time.Second)

	assertLobby(t, noa, code, "Noa host you")
	client.Get("/rooms/" + code).AssertInertia("rooms/Join")
}

func TestPlayersWhoHaveGoneAreClearedOutBeforeAnyoneNewComesIn(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	client.Travel(3 * time.Minute)
	noa := client.NewBrowser()

	joinRoom(noa, code, "dana").AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, noa, code, "dana host you")
}
