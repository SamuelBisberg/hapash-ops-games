package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

const removedFromRoom = "The Host removed you from this Room."

func TestTheHostRemovesAPlayer(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")
	lobby := noa.Get("/rooms/" + code)

	client.Delete(playerPath(t, client, code, "Noa")).AssertRedirectToRoute("rooms.show", code)

	assertLobby(t, client, code, "Dana host you")
	// The next poll of their Lobby lands them on the Hub...
	assertSentToTheHub(lobby.ReloadOnly("room"), removedFromRoom)
}

func TestARemovedPlayerCannotRejoinTheRoom(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")
	client.Delete(playerPath(t, client, code, "Noa"))

	assertSentToTheHub(noa.Get("/rooms/"+code), removedFromRoom)
	assertSentToTheHub(joinRoom(noa, code, "Another Name"), removedFromRoom)
	typeCode(noa, code).AssertRedirect("/").AssertInvalidMessage("code", removedFromRoom)

	assertLobby(t, client, code, "Dana host you")
}

func TestARemovedAccountCannotRejoinFromAnotherBrowser(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	user := client.Create(factories.User, func(u *models.User) { u.Name = "Noa" })
	noa := client.NewBrowser().ActingAs(&user)
	noa.Post("/rooms/"+code+"/players", url.Values{})
	client.Delete(playerPath(t, client, code, "Noa"))

	assertSentToTheHub(client.NewBrowser().ActingAs(&user).Get("/rooms/"+code), removedFromRoom)
}

func TestTheHostRemovesAPlayerWhoHasJustLeftForGood(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")
	// The Host's Lobby still lists them...
	noas := playerPath(t, client, code, "Noa")
	leave(t, noa, code, "Noa")

	client.Delete(noas).AssertRedirectToRoute("rooms.show", code)

	assertSentToTheHub(joinRoom(noa, code, "Noa"), removedFromRoom)
}

func TestOnlyTheHostRemovesPlayers(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	noa, gil := client.NewBrowser(), client.NewBrowser()
	joinRoom(noa, code, "Noa")
	joinRoom(gil, code, "Gil")

	noa.Delete(playerPath(t, client, code, "Gil")).AssertForbidden()
	noa.Delete(playerPath(t, client, code, "Dana")).AssertForbidden()
	client.NewBrowser().Delete(playerPath(t, client, code, "Gil")).AssertForbidden()

	assertLobby(t, client, code, "Dana host you", "Noa", "Gil")
}

func TestTheHostOfOneRoomCannotRemoveAPlayerOfAnother(t *testing.T) {
	client := tests.New(t)
	code := createRoom(t, client, "Dana")
	gil := client.NewBrowser()
	other := createRoom(t, gil, "Gil")
	noa := client.NewBrowser()
	joinRoom(noa, other, "Noa")

	elsewhere := playerPath(t, gil, other, "Noa")
	client.Delete("/rooms/" + code + elsewhere[len("/rooms/"+other):]).AssertNotFound()
	client.Delete("/rooms/" + code + "/players/nobody").AssertNotFound()

	assertLobby(t, gil, other, "Gil host you", "Noa")
}
