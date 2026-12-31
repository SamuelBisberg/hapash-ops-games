package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
)

func endMatch(player *laraveltest.Client, code string) *webtest.Response {
	return player.From("/rooms/" + code).Delete("/rooms/" + code + "/matches")
}

func TestTheHostEndsAMatchWithoutAWinner(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	newMatch(t, dana, noa, code)

	endMatch(dana, code).AssertValid()

	for _, player := range []*laraveltest.Client{dana, noa} {
		if match := matchIn(player, code); match != nil {
			t.Errorf("want the Lobby, got %+v", match)
		}
	}
	dana.AssertDatabaseHas("matches", db.Values{"status": models.MatchAbandoned, "deadline": nil})
	newMatch(t, dana, noa, code)
}

func TestOnlyTheHostEndsAMatch(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	newMatch(t, dana, noa, code)

	endMatch(noa, code).AssertInvalidMessage("end", "Only the Host can end a Match.")
	endMatch(dana.NewBrowser(), code).AssertInvalidMessage("end", "You aren't in this Room.")

	dana.AssertDatabaseHas("matches", db.Values{"status": models.MatchPlaying})
}

func TestEndingAMatchThatIsOverKeepsItsResult(t *testing.T) {
	dana, noa, code := ticTacToeRoom(t)
	first, second := newMatch(t, dana, noa, code)
	takeInTurns(first, second, code, 0, 3, 1, 4, 2)

	endMatch(dana, code).AssertValid()

	dana.AssertDatabaseHas("matches", db.Values{"status": models.MatchFinished})
}

func TestEndingAMemoryMatchGoesBackToTheStart(t *testing.T) {
	client := playingMemoryMatch(t)

	client.Delete("/memory-match").AssertRedirectToRoute("memory-match")

	client.Get("/memory-match").AssertProp("match", nil)
	client.AssertDatabaseHas("matches", db.Values{"status": models.MatchAbandoned})
}
