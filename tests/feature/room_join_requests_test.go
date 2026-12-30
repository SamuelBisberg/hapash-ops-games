package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

// lateArrival is a Room where Dana, its Host, and Noa are playing a Match, and Gil
// is still outside.
func lateArrival(t *testing.T) (dana, noa, gil *laraveltest.Client, code string) {
	t.Helper()

	dana, noa, code = ticTacToeRoom(t)
	setReady(noa, code)
	start(dana, code).AssertValid()

	return dana, noa, dana.NewBrowser(), code
}

// assertAsked checks that the Player is waiting for the Host to answer.
func assertAsked(page *webtest.Response, code string) {
	page.AssertValid().AssertInertia("rooms/Waiting").AssertProp("code", code)
}

type shownRequest struct {
	ID       int64  `json:"id"`
	Nickname string `json:"nickname"`
}

func shownRequests(player *laraveltest.Client, code string) []shownRequest {
	return player.Get("/rooms/" + code).Prop[[]shownRequest]("room.requests")
}

// assertRequests checks the Join Requests that the Player is asked to answer.
func assertRequests(t *testing.T, player *laraveltest.Client, code string, want ...string) {
	t.Helper()

	var got []string
	for _, request := range shownRequests(player, code) {
		got = append(got, request.Nickname)
	}
	if !slices.Equal(got, want) {
		t.Errorf("want Join Requests from %q, got %q", want, got)
	}
}

// requestPath is where the Join Request of this Nickname is, as the Host sees it.
func requestPath(t *testing.T, host *laraveltest.Client, code, nickname string) string {
	t.Helper()

	for _, request := range shownRequests(host, code) {
		if request.Nickname == nickname {
			return "/rooms/" + code + "/join-requests/" + strconv.FormatInt(request.ID, 10)
		}
	}
	t.Fatalf("%q has no Join Request", nickname)

	return ""
}

const (
	accept  = "accept"
	decline = "decline"
)

// answer sends what the Accept and Decline buttons do.
func answer(player *laraveltest.Client, code, path, how string) *webtest.Response {
	from := player.From("/rooms/" + code)
	if how == accept {
		return from.Put(path, nil)
	}

	return from.Delete(path)
}

// assertWaitingForTheNextMatch checks who the Player sees as in the Room but not in
// the running Match.
func assertWaitingForTheNextMatch(t *testing.T, player *laraveltest.Client, code string, want ...string) {
	t.Helper()

	var got []string
	for _, listed := range player.Get("/rooms/" + code).Prop[[]struct {
		Nickname string `json:"nickname"`
		Waits    bool   `json:"waits"`
	}]("room.players") {
		if listed.Waits {
			got = append(got, listed.Nickname)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("want %q waiting for the next Match, got %q", want, got)
	}
}

// playOut has Dana and Noa fill the board until the Match is over.
func playOut(t *testing.T, dana, noa *laraveltest.Client, code string) {
	t.Helper()

	first, second := dana, noa
	for _, seated := range matchIn(dana, code).Players {
		if seated.You && seated.Seat == 1 {
			first, second = noa, dana
		}
	}
	// The first to move takes the top row while the second takes the one below.
	for i, square := range []int{0, 3, 1, 4, 2} {
		take([]*laraveltest.Client{first, second}[i%2], code, square).AssertValid()
	}
}

func TestJoiningByLinkWhileAMatchIsPlayedAsksTheHost(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	gil.Get("/rooms/" + code).AssertInertia("rooms/Join")

	assertAsked(joinRoom(gil, code, "Gil"), code)

	assertAsked(gil.Get("/rooms/"+code), code)
	assertLobby(t, dana, code, "Dana host you", "Noa")
	dana.AssertDatabaseHas("room_players", db.Values{"nickname": "Gil", "status": "requested"})
}

func TestTypingTheCodeWhileAMatchIsPlayedAsksTheHost(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	user := dana.Create(factories.User, func(u *models.User) { u.Name = "Gil" })
	gil = gil.ActingAs(&user)

	assertAsked(typeCode(gil, strings.ToLower(code)), code)
	assertAsked(typeCode(gil, code), code)

	dana.AssertDatabaseCount("room_players", 3)
	assertLobby(t, dana, code, "Dana host you", "Noa")
}

func TestTheHostAcceptsAJoinRequestAndThePlayerWaitsForTheNextMatch(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	waiting := gil.Get("/rooms/" + code)

	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).
		AssertRedirectToRoute("rooms.show", code).AssertValid()

	// The next check of their waiting page lands them in the Room...
	waiting.ReloadOnly("request").
		AssertInertia("rooms/Show").
		AssertProp("room.playing", true).
		AssertProp("room.match", nil)
	assertLobby(t, gil, code, "Dana host", "Noa", "Gil you")
	assertRequests(t, dana, code)
	// Everyone in the Room sees who waits for the next Match.
	for _, member := range []*laraveltest.Client{dana, noa, gil} {
		assertWaitingForTheNextMatch(t, member, code, "Gil")
	}
}

func TestOnlyTheHostIsShownJoinRequests(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")

	assertRequests(t, dana, code, "Gil")
	assertRequests(t, noa, code)
}

func TestADeclinedPlayerIsToldAndCanComeInAfterTheMatch(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	waiting := gil.Get("/rooms/" + code)

	answer(dana, code, requestPath(t, dana, code, "Gil"), decline).
		AssertRedirectToRoute("rooms.show", code).AssertValid()

	waiting.ReloadOnly("request").AssertInertia("rooms/Join").AssertProp("declined", true)
	assertRequests(t, dana, code)
	assertLobby(t, dana, code, "Dana host you", "Noa")

	playOut(t, dana, noa, code)
	joinRoom(gil, code, "Gil").AssertValid().AssertInertia("rooms/Show")
}

func TestAFullRoomTakesNoJoinRequests(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	fill(t, dana, code, 14)

	const full = "This Room is full."
	assertSentToTheHub(gil.Get("/rooms/"+code), full)
	assertSentToTheHub(joinRoom(gil, code, "Gil"), full)

	dana.AssertDatabaseMissing("room_players", db.Values{"status": "requested"})
}

func TestARoomThatFillsUpCannotTakeAWaitingPlayer(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	// Gil's request takes no place, so the Room has room for thirteen more.
	fill(t, dana, code, 14)

	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).
		AssertRedirect("/rooms/"+code).
		AssertInvalidMessage("request", "This Room is full.")

	assertRequests(t, dana, code, "Gil")
	// They are still waiting, in a Room that is full to anyone else.
	assertAsked(gil.Get("/rooms/"+code), code)
}

func TestARemovedPlayerCannotAskToJoin(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	playOut(t, dana, noa, code)
	joinRoom(gil, code, "Gil")
	dana.Delete(playerPath(t, dana, code, "Gil"))
	setReady(noa, code)
	start(dana, code).AssertValid()

	assertSentToTheHub(gil.Get("/rooms/"+code), removedFromRoom)
	assertSentToTheHub(joinRoom(gil, code, "Gil"), removedFromRoom)

	assertRequests(t, dana, code)
}

func TestOnlyTheHostAnswersJoinRequests(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	path := requestPath(t, dana, code, "Gil")

	for _, how := range []string{accept, decline} {
		answer(noa, code, path, how).AssertForbidden()
		answer(gil, code, path, how).AssertForbidden()
		answer(dana.NewBrowser(), code, path, how).AssertForbidden()
	}

	assertAsked(gil.Get("/rooms/"+code), code)
	assertLobby(t, dana, code, "Dana host you", "Noa")
}

func TestARequestCanOnlyBeAnsweredInItsOwnRoom(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	path := requestPath(t, dana, code, "Gil")
	other := createRoom(t, dana.NewBrowser(), "Eli")

	answer(dana, other, "/rooms/"+other+path[len("/rooms/"+code):], accept).AssertNotFound()

	assertAsked(gil.Get("/rooms/"+code), code)
}

func TestAnswersToARequestThatIsNoLongerWaitingChangeNothing(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	path := requestPath(t, dana, code, "Gil")
	answer(dana, code, path, accept).AssertValid()

	// A second click, from a list that hasn't caught up...
	answer(dana, code, path, decline).AssertRedirectToRoute("rooms.show", code).AssertValid()

	assertLobby(t, dana, code, "Dana host you", "Noa", "Gil")
}

func TestARequestersNicknameIsHeldWhileTheyWait(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")

	joinRoom(dana.NewBrowser().From("/rooms/"+code), code, "gIL").
		AssertInvalidMessage("nickname", "Someone in this Room already has this Nickname.")

	assertRequests(t, dana, code, "Gil")
}

func TestANewHostInheritsPendingJoinRequests(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")

	leave(t, dana, code, "Dana").AssertValid()

	assertRequests(t, noa, code, "Gil")
	answer(noa, code, requestPath(t, noa, code, "Gil"), accept).AssertValid()
	assertLobby(t, gil, code, "Noa host", "Gil you")
}

// With nobody left to answer, and no Host to have said yes, nobody is let in.
func TestRequestsLapseWhenEveryoneHasLeftTheRoom(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	eli := dana.NewBrowser()
	joinRoom(gil, code, "Gil")
	joinRoom(eli, code, "Eli")
	waiting := gil.Get("/rooms/" + code)

	leave(t, dana, code, "Dana")
	leave(t, noa, code, "Noa")

	waiting.ReloadOnly("request").
		AssertInertia("rooms/Join").
		AssertProp("lapsed", true).
		AssertProp("declined", false)
	dana.AssertDatabaseMissing("room_players", db.Values{"status": "requested"})
	dana.AssertDatabaseMissing("room_players", db.Values{"status": "member"})

	// The Room has nobody to ask now, so they can come straight in.
	joinRoom(eli, code, "Eli").AssertValid().AssertInertia("rooms/Show")
	assertLobby(t, eli, code, "Eli host you")
}

func TestRequestsLapseWhenEveryoneInTheRoomHasGoneSilent(t *testing.T) {
	_, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	waiting := gil.Get("/rooms/" + code)

	// Only Gil's browser is still checking in.
	gil.Travel(time.Minute)
	waiting.ReloadOnly("request").AssertInertia("rooms/Waiting")
	gil.Travel(time.Minute)

	waiting.ReloadOnly("request").AssertInertia("rooms/Join").AssertProp("lapsed", true)
}

func TestARoomNobodyIsInLetsTheNextPlayerStraightIn(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	leave(t, dana, code, "Dana")
	leave(t, noa, code, "Noa")

	joinRoom(gil, code, "Gil").AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, gil, code, "Gil host you")
}

func TestARequestLapsesWhenItsPlayerCancelsIt(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	id := joinRoom(gil, code, "Gil").Prop[int64]("request.id")

	gil.Delete("/rooms/" + code + "/players/" + strconv.FormatInt(id, 10)).AssertRedirectToRoute("home")

	assertRequests(t, dana, code)
	gil.Get("/rooms/"+code).AssertInertia("rooms/Join").AssertProp("declined", false)
}

func TestARequestLapsesWhenItsPlayerStopsCheckingIn(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")

	checkInFor(dana, 1, code, dana, noa)
	assertRequests(t, dana, code, "Gil")
	checkInFor(dana, 1, code, dana, noa)

	assertRequests(t, dana, code)
	gil.Get("/rooms/" + code).AssertInertia("rooms/Join")
}

func TestARequestStandsWhileItsPlayerWaits(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	waiting := gil.Get("/rooms/" + code)

	for range 5 {
		checkInFor(dana, 1, code, dana, noa)
		waiting.ReloadOnly("request").AssertInertia("rooms/Waiting").AssertProp("request.nickname", "Gil")
	}

	assertRequests(t, dana, code, "Gil")
}

func TestARequestLapsesWhenItsAccountIsDeleted(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	gil.Post("/register", signup(url.Values{"name": {"Gil"}, "email": {"gil@example.com"}}))
	joinRoom(gil, code, "").AssertValid()

	deleteAccount(gil, `{"password":"correct-horse"}`).AssertGuest()

	assertRequests(t, dana, code)
	dana.AssertDatabaseHas("room_players", db.Values{"nickname": "Deleted Player", "status": "left"})
}

func TestSlowedDownCodeGuessingDoesNotPutOutAWaitingPlayer(t *testing.T) {
	_, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")

	// Someone else on the same network uses up its wrong codes...
	guesser := gil.NewBrowser()
	for range 25 {
		typeCode(guesser, "ZZZZZ")
	}

	assertAsked(gil.Get("/rooms/"+code), code)
}

func TestADeclinedPlayerCanAskAgain(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	answer(dana, code, requestPath(t, dana, code, "Gil"), decline).AssertValid()

	assertAsked(joinRoom(gil, code, "Gil"), code)

	assertRequests(t, dana, code, "Gil")
}

func TestADeclinedPlayerIsToldEvenIfTheRoomHasFilledSince(t *testing.T) {
	dana, _, gil, code := lateArrival(t)
	joinRoom(gil, code, "Gil")
	answer(dana, code, requestPath(t, dana, code, "Gil"), decline).AssertValid()
	fill(t, dana, code, 14)

	gil.Get("/rooms/"+code).AssertInertia("rooms/Join").AssertProp("declined", true)
}
