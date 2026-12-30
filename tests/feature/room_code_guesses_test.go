package feature_test

import (
	"testing"
	"time"

	"app/tests"
)

const tooManyCodes = "Too many wrong codes."

func TestWrongCodesAreSlowedDown(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	guesser := client.NewBrowser()

	// Both ways in count, and so would a new session...
	for range 10 {
		typeCode(guesser, "ZZZZZ").AssertInvalidMessage("code", noSuchRoom)
		assertSentToTheHub(client.NewBrowser().Get("/rooms/YYYYY"), noSuchRoom)
	}

	typeCode(guesser, "ZZZZZ").AssertInvalidMessage("code", tooManyCodes)
	// The right code is refused too, so a guesser learns nothing...
	typeCode(guesser, code).AssertInvalidMessage("code", tooManyCodes)
	assertSentToTheHub(joinRoom(guesser, code, "Noa"), tooManyCodes)
	assertSentToTheHub(guesser.Get("/rooms/"+code), tooManyCodes)
	assertLobby(t, client, code, "Dana host you")

	client.Travel(time.Minute)

	typeCode(guesser, code).AssertValid().AssertInertia("rooms/Join")
}

func TestAPlayerInARoomIsNeverSlowedDown(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	// Everyone in an office shares an address...
	for range 25 {
		typeCode(client.NewBrowser(), "ZZZZZ")
	}

	assertLobby(t, client, code, "Dana host you")
	typeCode(client, code).AssertValid().AssertInertia("rooms/Show")
}

func TestOneNetworksWrongCodesDontSlowAnother(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")

	for range 25 {
		typeCode(client.NewBrowser().WithIP("203.0.113.7"), "ZZZZZ")
	}

	typeCode(client.NewBrowser(), code).AssertValid().AssertInertia("rooms/Join")
}

func TestRightCodesAreNotCounted(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	closedRoom(client, "ABCDE")

	for range 25 {
		client.NewBrowser().Get("/rooms/" + code).AssertInertia("rooms/Join")
		assertSentToTheHub(client.NewBrowser().Get("/rooms/ABCDE"), "This Room is closed.")
	}

	typeCode(client.NewBrowser(), "ZZZZZ").AssertInvalidMessage("code", noSuchRoom)
}
