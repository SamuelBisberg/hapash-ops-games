package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestDeletingAnAccountUnlinksItsMatchesAndRenamesThem(t *testing.T) {
	client := withAnUnshuffledDeck(tests.New(t))
	client.Post("/register", signup(nil))
	client.Post("/memory-match", nil)
	solve(client, 0)
	client.Post("/memory-match", nil)

	deleteAccount(client, `{"password":"correct-horse"}`).AssertGuest()

	client.AssertDatabaseCount("match_players", 2)
	client.AssertDatabaseMissing("match_players", db.Values{"nickname": "Dana"})
	client.AssertDatabaseHas("match_players", db.Values{
		"user_id": nil, "guest_key": nil, "nickname": "Deleted Player", "score": 8, "outcome": "won",
	})
	client.Get("/memory-match").AssertProp("match", nil)
}

func TestDeletingAnAccountTakesItOutOfItsRoomsAndRenamesItThere(t *testing.T) {
	client := tests.New(t)
	client.Post("/register", signup(nil))
	code := createRoom(t, client, "")
	noa := client.NewBrowser()
	joinRoom(noa, code, "Noa")

	deleteAccount(client, `{"password":"correct-horse"}`).AssertGuest()

	assertLobby(t, noa, code, "Noa host you")
	client.AssertDatabaseCount("room_players", 2)
	client.AssertDatabaseMissing("room_players", db.Values{"nickname": "Dana"})
	client.AssertDatabaseHas("room_players", db.Values{
		"user_id": nil, "guest_key": nil, "nickname": "Deleted Player", "status": "left",
	})
}

func TestNobodyCanTakeTheNicknameOfADeletedPlayer(t *testing.T) {
	for _, name := range []string{"Deleted Player", "deleted player", "  DELETED PLAYER  "} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)

			client.Post("/register", signup(url.Values{"name": {name}})).
				AssertInvalidMessage("name", "This Nickname is taken.").
				AssertGuest()

			user := client.Create(factories.User)
			client.ActingAs(&user).Patch("/settings/profile", profile(name, user.Email)).
				AssertInvalidMessage("name", "This Nickname is taken.")
		})
	}
}
