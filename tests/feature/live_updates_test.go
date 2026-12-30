package feature_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
)

// updates is what has been broadcast to the browsers.
type updates struct {
	t    *testing.T
	fake *broadcasttest.Fake
	seen int
}

func listenForUpdates(t *testing.T, client *laraveltest.Client) *updates {
	return &updates{t: t, fake: broadcasttest.New(client)}
}

// channels is where updates have gone since it was last asked, each channel once. It
// checks too that each was sent at once, and said nothing but that something changed.
func (u *updates) channels() []string {
	u.t.Helper()

	all := u.fake.Broadcasts()
	var channels []string
	for _, sent := range all[u.seen:] {
		if sent.Name != "Updated" || sent.Queued || len(sent.Payload()) != 0 {
			u.t.Errorf("want an empty Updated, sent at once, got %s %s (queued %v)", sent.Name, sent.Data, sent.Queued)
		}
		for _, channel := range sent.Channels {
			channels = append(channels, channel.String())
		}
	}
	u.seen = len(all)
	slices.Sort(channels)

	return slices.Compact(channels)
}

func (u *updates) assert(want ...string) {
	u.t.Helper()

	if got := u.channels(); !slices.Equal(got, want) {
		u.t.Errorf("want updates on %q, got %q", want, got)
	}
}

// roomChannel is the channel that the screens of the Room with this code listen on.
func roomChannel(t *testing.T, client *laraveltest.Client, code string) string {
	t.Helper()

	return "rooms." + strconv.FormatInt(roomWithCode(t, client, code).ID, 10)
}

func TestJoiningARoomTellsItsScreensAndTheHub(t *testing.T) {
	dana := tests.New(t, socketsSwitchedOn())
	sent := listenForUpdates(t, dana)
	code := createRoom(t, dana, "Dana")
	sent.channels()

	joinRoom(dana.NewBrowser(), code, "Noa").AssertValid()

	sent.assert("hub", roomChannel(t, dana, code))
}

// watchedRoom is a Tic-Tac-Toe Room of Dana's and Noa's with sockets on. channel is
// the Room's, and sent has whatever is broadcast from now.
func watchedRoom(t *testing.T) (dana, noa *laraveltest.Client, code, channel string, sent *updates) {
	t.Helper()

	dana = tests.New(t, socketsSwitchedOn())
	sent = listenForUpdates(t, dana)
	code = createRoom(t, dana, "Dana")
	noa = dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	sent.channels()

	return dana, noa, code, roomChannel(t, dana, code), sent
}

func TestAChangeInTheLobbyTellsOnlyTheRoomsScreens(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)

	setReady(noa, code).AssertValid()
	sent.assert(room)

	unsetReady(noa, code).AssertValid()
	sent.assert(room)

	changeSettings(dana, code, 60, "none").AssertValid()
	sent.assert(room)

	switchGame(dana, code, "lowest-unique-number").AssertValid()
	sent.assert(room)

	switchGame(dana, code, "tic-tac-toe").AssertValid()
	joinRoom(dana.NewBrowser(), code, "Gil").AssertValid()
	sent.channels()

	pick(t, dana, code, "Dana", "Gil").AssertValid()
	sent.assert(room)
}

func TestLookingAtTheScreensTellsNobody(t *testing.T) {
	dana, noa, code, _, sent := watchedRoom(t)

	for _, player := range []*laraveltest.Client{dana, noa, dana.NewBrowser()} {
		player.Get("/rooms/" + code).AssertOK()
		player.Get("/").AssertOK()
	}

	sent.assert()
}

func TestWhatChangesNothingTellsNobody(t *testing.T) {
	dana, noa, code, _, sent := watchedRoom(t)

	start(dana, code).AssertInvalid("start")
	start(noa, code).AssertInvalid("start")
	changeSettings(dana, code, 30, "lose").AssertValid()
	switchGame(dana, code, "tic-tac-toe").AssertValid()
	joinRoom(noa, code, "Noa").AssertValid()
	joinRoom(dana.NewBrowser().From("/rooms/"+code), code, "Noa").AssertInvalid("nickname")

	sent.assert()
}

func TestAMatchTellsItsScreensAndTheHubAsItGoes(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)

	first, second := newMatch(t, dana, noa, code)
	sent.assert("hub", room)

	take(first, code, 4).AssertValid()
	sent.assert("hub", room)

	take(first, code, 0).AssertInvalid("choice")
	take(second, code, 4).AssertInvalid("choice")
	sent.assert()

	takeInTurns(second, first, code, 0, 1, 2, 7)
	sent.assert("hub", room)
}

func TestSecretPicksAreNotBroadcast(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	services.From(players[0].Context()).Sockets = true
	sent := listenForUpdates(t, players[0])
	startLowestUnique(players, code)
	sent.channels()

	// channels checks that nothing but that something changed is sent.
	pickAll(players, code, 7, 0, 0)

	sent.assert("hub", roomChannel(t, players[0], code))
}

func TestHidingAndShowingARoomTellsItsScreensAndTheHub(t *testing.T) {
	dana, _, code, room, sent := watchedRoom(t)

	setListed(dana, code, false).AssertValid()
	sent.assert("hub", room)

	setListed(dana, code, true).AssertValid()
	sent.assert("hub", room)
}

func TestJoinRequestsAndTheirAnswersTellTheRoomsScreensAndTheHub(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	newMatch(t, dana, noa, code)
	gil, liv := dana.NewBrowser(), dana.NewBrowser()
	sent.channels()

	joinRoom(gil, code, "Gil").AssertValid()
	sent.assert("hub", room)

	askToJoin(liv, liveRequestPath(t, dana, code), "Liv").AssertValid()
	sent.assert("hub", room)

	// Waiting tells nobody, as the Room's own screens don't.
	gil.Get("/rooms/" + code).AssertInertia("rooms/Waiting")
	liv.Get(liveRequestPath(t, dana, code)).AssertInertia("rooms/Waiting")
	sent.assert()

	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).AssertValid()
	sent.assert("hub", room)

	answer(dana, code, requestPath(t, dana, code, "Liv"), decline).AssertValid()
	sent.assert("hub", room)

	liv.Delete(liveRequestPath(t, dana, code))
	sent.assert()

	askToJoin(dana.NewBrowser(), liveRequestPath(t, dana, code), "Ava").AssertValid()
	sent.channels()
	liv = dana.NewBrowser()
	askToJoin(liv, liveRequestPath(t, dana, code), "Liv2").AssertValid()
	sent.channels()
	liv.Delete(liveRequestPath(t, dana, code))
	sent.assert("hub", room)
}

func TestTheScreensOfAWaitingPlayerListenToTheRoomsChannel(t *testing.T) {
	dana, noa, code, room, _ := watchedRoom(t)
	newMatch(t, dana, noa, code)
	gil, liv := dana.NewBrowser(), dana.NewBrowser()

	dana.Get("/rooms/"+code).AssertProp("room.channel", room)
	joinRoom(gil, code, "Gil").AssertInertia("rooms/Waiting").AssertProp("channel", room)
	askToJoin(liv, liveRequestPath(t, dana, code), "Liv").AssertInertia("rooms/Waiting").AssertProp("channel", room)
}

func TestLeavingAndRemovalTellTheRoomsScreensAndTheHub(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	gil := dana.NewBrowser()
	joinRoom(gil, code, "Gil").AssertValid()
	gilsPlace := playerPath(t, dana, code, "Gil")
	sent.channels()

	leave(t, noa, code, "Noa").AssertRedirectToRoute("home")
	sent.assert("hub", room)

	dana.Delete(gilsPlace).AssertValid()
	sent.assert("hub", room)
}

// Nothing runs on a timer, so these are sent when the next look applies them.

func TestATimeLimitThatRanOutIsToldOfOnce(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	newMatch(t, dana, noa, code)
	sent.channels()

	dana.Travel(30 * time.Second)
	noa.Get("/rooms/" + code).AssertOK()
	sent.assert("hub", room)

	noa.Get("/rooms/" + code).AssertOK()
	sent.assert()
}

func TestTheHubTellsOfWhatItFindsOverdue(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	newMatch(t, dana, noa, code)
	sent.channels()

	dana.Travel(30 * time.Second)
	dana.NewBrowser().Get("/").AssertOK()

	sent.assert("hub", room)
}

func TestAPlayerWhoGoesSilentIsToldOf(t *testing.T) {
	dana, _, code, room, sent := watchedRoom(t)

	checkInFor(dana, 1, code, dana)
	sent.assert()

	checkInFor(dana, 1, code, dana)
	sent.assert("hub", room)
}

func TestARoomThatClosesIsToldOf(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	checkInFor(dana, 59, code, dana, noa)
	sent.assert()

	checkInFor(dana, 1, code, dana)

	sent.assert("hub", room)
}

func TestAMatchThatEverybodyAbandonedIsToldOf(t *testing.T) {
	dana, noa, code, room, sent := watchedRoom(t)
	newMatch(t, dana, noa, code)
	sent.channels()

	dana.Travel(2 * time.Minute)
	dana.NewBrowser().Get("/").AssertOK()

	sent.assert("hub", room)
}

func TestFinishingASinglePlayerMatchTellsOnlyTheHub(t *testing.T) {
	client := withAnUnshuffledDeck(tests.New(t, socketsSwitchedOn()))
	sent := listenForUpdates(t, client)
	client.Post("/memory-match", nil).AssertValid()

	for card := range 15 {
		flip(client, card).AssertValid()
	}
	sent.assert()

	flip(client, 15).AssertValid()

	sent.assert("hub")
}

func TestDeletingAnAccountTellsItsRoomsScreensAndTheHub(t *testing.T) {
	dana := tests.New(t, socketsSwitchedOn())
	sent := listenForUpdates(t, dana)
	playerWithAnAccount(dana)
	dana.Post("/login", login(nil))
	code := createRoom(t, dana, "Dana")
	noa := dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	room := roomChannel(t, dana, code)
	sent.channels()

	deleteAccount(dana, `{"password":"password"}`).AssertRedirectToRoute("home")
	sent.assert("hub", room)

	// The Host role passes on when the Room is next looked at, which is a change too.
	noa.Get("/rooms/" + code).AssertOK()
	sent.assert("hub", room)
}

func TestNothingIsBroadcastWhileSocketsAreOff(t *testing.T) {
	dana := tests.New(t)
	broadcasts := broadcasttest.New(dana)
	code := createRoom(t, dana, "Dana")
	noa := dana.NewBrowser()
	joinRoom(noa, code, "Noa").AssertValid()
	first, _ := newMatch(t, dana, noa, code)
	take(first, code, 4).AssertValid()

	broadcasts.AssertNothingBroadcasted()
}

func TestAnUpdateThatCannotBeSentIsReportedAndFailsNothing(t *testing.T) {
	// A socket server that never answers.
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	dana := tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{
		"REVERB_HOST": address.Hostname(), "REVERB_PORT": address.Port(),
	}))
	code := createRoom(t, dana, "Dana")

	joinRoom(dana.NewBrowser(), code, "Noa").AssertValid().AssertInertia("rooms/Show")

	assertLobby(t, dana, code, "Dana host you", "Noa")
	// Given up on well before the framework's ten seconds.
	dana.AssertReported(context.DeadlineExceeded)
}

func TestTheBrowserIsToldWhereToConnectWhileSocketsAreOn(t *testing.T) {
	client := tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{
		"REVERB_HOST": "sockets.example.com", "REVERB_PORT": "443", "REVERB_SCHEME": "https",
	}))

	client.Get("/").
		AssertProp("sockets", map[string]any{"key": "app-key", "host": "sockets.example.com", "port": 443, "scheme": "https"}).
		AssertDontSee("app-secret")
}

func TestTheBrowserIsToldNothingToConnectToWhileSocketsAreOff(t *testing.T) {
	// Credentials alone don't switch them on.
	client := tests.New(t, socketsSwitchedOn(), laraveltest.Env(map[string]string{"SOCKETS_ENABLED": "false"}))

	client.Get("/").AssertProp("sockets", nil).AssertDontSee("app-key")
}
