package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func liveRequestPath(t *testing.T, client *laraveltest.Client, code string) string {
	t.Helper()

	return "/live/" + strconv.FormatInt(roomWithCode(t, client, code).ID, 10) + "/join-request"
}

// askToJoin sends what the Ask to join button on the Hub does.
func askToJoin(player *laraveltest.Client, path, nickname string) *webtest.Response {
	return player.From("/").Post(path, url.Values{"nickname": {nickname}})
}

// assertAskedFromTheHub checks that the Player is waiting for the Host, and hasn't
// been told the code, which would let them walk in between Matches.
func assertAskedFromTheHub(t *testing.T, page *webtest.Response, code string) {
	t.Helper()

	page.AssertValid().
		AssertInertia("rooms/Waiting").
		AssertProp("game.name", "Tic-Tac-Toe").
		AssertPropMissing("code").
		AssertDontSee(code)
}

// assertNotAsked checks that the Player was told why on the Hub, and that no Join
// Request came of it.
func assertNotAsked(response *webtest.Response, client *laraveltest.Client, message string) {
	response.AssertRedirect("/").AssertInvalidMessage("live", message)
	client.AssertDatabaseMissing("room_players", db.Values{"status": "requested"})
}

const (
	roomHidden   = "This Room is hidden."
	noMatchToAsk = "This Room has no Match running, so it can't be asked into from here."
)

func TestAPlayerAsksToJoinFromTheListWithoutLearningTheCode(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)

	assertAskedFromTheHub(t, askToJoin(gil, path, "Gil"), code)

	assertAskedFromTheHub(t, gil.Get(path), code)
	assertRequests(t, dana, code, "Gil")
	assertLobby(t, noa, code, "Dana host", "Noa you")
	if got := onlyLive(t, gil).Yours; got != "requested" {
		t.Errorf("want the Room marked as asked for, got %q", got)
	}
}

func TestAnAccountAsksToJoinUnderItsOwnNickname(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	user := dana.Create(factories.User, func(u *models.User) { u.Name = "Gil" })
	gil = gil.ActingAs(&user)

	assertAskedFromTheHub(t, askToJoin(gil, liveRequestPath(t, dana, code), ""), code)

	assertRequests(t, dana, code, "Gil")
}

func TestAGuestGivesANicknameBeforeAsking(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)

	askToJoin(gil, path, "").AssertInvalid("nickname")
	dana.Create(factories.User, func(u *models.User) { u.Name = "Eli" })
	askToJoin(gil, path, "eli").AssertInvalidMessage("nickname", "This Nickname is taken.")
	askToJoin(gil, path, "nOA").AssertInvalidMessage("nickname", "Someone in this Room already has this Nickname.")
	dana.AssertDatabaseMissing("room_players", db.Values{"status": "requested"})

	askToJoin(gil, path, "Gil").AssertValid()

	// The Hub remembers it, so as not to ask again.
	gil.Get("/").AssertProp("nickname", "Gil")
}

func TestAnAcceptedPlayerFromTheListIsTakenIntoTheRoom(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	waiting := askToJoin(gil, liveRequestPath(t, dana, code), "Gil")

	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).AssertValid()

	// The next check of their waiting page lands them in the Room...
	waiting.ReloadOnly("request").AssertInertia("rooms/Show").AssertProp("room.code", code)
	assertLobby(t, gil, code, "Dana host", "Noa", "Gil you")
}

func TestADeclinedPlayerFromTheListIsToldOnTheHub(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	askToJoin(gil, path, "Gil")

	answer(dana, code, requestPath(t, dana, code, "Gil"), decline).AssertValid()

	gil.Get(path).
		AssertRedirectToRoute("home").
		AssertInvalidMessage("live", "The Host declined your request to join.")
}

func TestAPlayerCancelsARequestMadeFromTheList(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	askToJoin(gil, path, "Gil")

	gil.Delete(path).AssertRedirectToRoute("home")

	assertRequests(t, dana, code)
}

func TestWaitingKeepsARequestFromTheListAlive(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	waiting := askToJoin(gil, path, "Gil")

	for range 5 {
		checkInFor(dana, 1, code, dana, noa)
		waiting.ReloadOnly("request").AssertInertia("rooms/Waiting")
	}
	assertRequests(t, dana, code, "Gil")

	checkInFor(dana, 3, code, dana, noa)

	assertRequests(t, dana, code)
	gil.Get(path).AssertRedirectToRoute("home")
}

// The page of a request is open to any browser, so it gives nothing away.
func TestSomeoneWhoHasNotAskedLearnsNothingOfTheRoom(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)

	gil.Get(path).AssertRedirectToRoute("home").AssertValid().AssertDontSee(code)

	// Those in the Room have the code already.
	noa.Get(path).AssertRedirectToRoute("rooms.show", code)
	askToJoin(noa, path, "Noa").AssertValid().AssertInertia("rooms/Show")
	assertLobby(t, noa, code, "Dana host", "Noa you")
}

func TestAHiddenRoomRefusesRequestsFromTheList(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	setListed(dana, code, false)

	// Sent from a list that was fetched before the Room was hidden, or by hand...
	assertNotAsked(askToJoin(gil, path, "Gil"), dana, roomHidden)

	// The code still works.
	assertAsked(joinRoom(gil, code, "Gil"), code)
}

func TestHidingARoomLeavesTheRequestsAlreadyMade(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	askToJoin(gil, path, "Gil")

	setListed(dana, code, false)

	assertAskedFromTheHub(t, gil.Get(path), code)
	assertRequests(t, dana, code, "Gil")
}

func TestARoomBetweenMatchesRefusesRequestsFromTheList(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	playOut(t, dana, noa, code)

	assertNotAsked(askToJoin(gil, path, "Gil"), dana, noMatchToAsk)
	dana.AssertDatabaseCount("room_players", 2)
}

func TestAFullRoomIsListedAsFullAndRefusesRequests(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	fill(t, dana, code, 14)

	if !onlyLive(t, gil).Full {
		t.Error("want the Room listed as full")
	}
	assertNotAsked(askToJoin(gil, liveRequestPath(t, dana, code), "Gil"), dana, "This Room is full.")
}

func TestAnIdleRoomRefusesRequestsFromTheList(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)

	gil.Travel(time.Hour)

	assertNotAsked(askToJoin(gil, path, "Gil"), dana, roomClosed)
}

func TestARemovedPlayerCannotAskFromTheList(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	playOut(t, dana, noa, code)
	joinRoom(gil, code, "Gil")
	dana.Delete(playerPath(t, dana, code, "Gil"))
	newMatch(t, dana, noa, code)
	path := liveRequestPath(t, dana, code)

	assertNotAsked(askToJoin(gil, path, "Gil"), dana, removedFromRoom)
	gil.Get(path).AssertRedirectToRoute("home").AssertDontSee(code)
}

func TestARoomThatDoesNotExistCannotBeAsked(t *testing.T) {
	_, _, gil, _ := liveRoom(t)

	for _, path := range []string{"/live/999999999/join-request", "/live/nonsense/join-request"} {
		askToJoin(gil, path, "Gil").AssertNotFound()
		gil.Get(path).AssertNotFound()
		gil.Delete(path).AssertNotFound()
	}
}

func TestARequestFromTheListLapsesWhenEveryoneHasLeftAndGivesNoCodeAway(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	path := liveRequestPath(t, dana, code)
	askToJoin(gil, path, "Gil")

	leave(t, dana, code, "Dana")
	leave(t, noa, code, "Noa")

	gil.Get(path).
		AssertRedirectToRoute("home").
		AssertInvalidMessage("live", "Everyone left that Room before the Host answered you.").
		AssertDontSee(code)
	dana.AssertDatabaseHas("room_players", db.Values{"nickname": "Gil", "status": "lapsed"})
}
