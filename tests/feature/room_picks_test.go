package feature_test

import (
	"net/url"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

// crowdedRoom is a Tic-Tac-Toe Room that Dana, its Host, Noa and Gil came into in that
// order, so that one more is in it than the Game takes.
func crowdedRoom(t *testing.T) (dana, noa, gil *laraveltest.Client, code string) {
	t.Helper()

	dana, noa, code = ticTacToeRoom(t)
	gil = comeIn(t, dana, code, "Gil")

	return dana, noa, gil, code
}

// comeIn has one more Player join the Room, a second after those in it.
func comeIn(t *testing.T, host *laraveltest.Client, code, nickname string) *laraveltest.Client {
	t.Helper()

	host.Travel(time.Second)
	player := host.NewBrowser()
	joinRoom(player, code, nickname).AssertValid()

	return player
}

// playing is who the Lobby shows as playing the next Match.
func playing(player *laraveltest.Client, code string) []string {
	var picked []string
	for _, listed := range player.Get("/rooms/" + code).Prop[[]struct {
		Nickname string `json:"nickname"`
		Plays    bool   `json:"plays"`
	}]("room.players") {
		if listed.Plays {
			picked = append(picked, listed.Nickname)
		}
	}

	return picked
}

func assertPlaying(t *testing.T, player *laraveltest.Client, code string, want ...string) {
	t.Helper()

	if got := playing(player, code); !slices.Equal(got, want) {
		t.Errorf("want %q to play, got %q", want, got)
	}
}

// placeIDs is the ids of these Players, as the Lobby that viewer sees has them.
func placeIDs(t *testing.T, viewer *laraveltest.Client, code string, nicknames ...string) url.Values {
	t.Helper()

	ids := map[string]string{}
	for _, listed := range viewer.Get("/rooms/" + code).Prop[[]struct {
		ID       int64  `json:"id"`
		Nickname string `json:"nickname"`
	}]("room.players") {
		ids[listed.Nickname] = strconv.FormatInt(listed.ID, 10)
	}

	form := url.Values{}
	for _, nickname := range nicknames {
		if ids[nickname] == "" {
			t.Fatalf("%q is not in the Lobby", nickname)
		}
		form.Add("players[]", ids[nickname])
	}

	return form
}

// sendPick sends what the Lobby's choice of who plays does.
func sendPick(player *laraveltest.Client, code string, form url.Values) *webtest.Response {
	return player.From("/rooms/"+code).Put("/rooms/"+code+"/picks", form)
}

func pick(t *testing.T, host *laraveltest.Client, code string, nicknames ...string) *webtest.Response {
	t.Helper()

	return sendPick(host, code, placeIDs(t, host, code, nicknames...))
}

// playToTheEnd has the two who are in the Match take squares until one of them wins.
func playToTheEnd(t *testing.T, code string, two ...*laraveltest.Client) {
	t.Helper()

	first, second := two[0], two[1]
	match := matchIn(first, code)
	for _, seated := range match.Players {
		if seated.You && seated.Seat != *match.Board.Turn {
			first, second = second, first
		}
	}
	takeInTurns(first, second, code, 0, 3, 1, 4, 2)
}

func TestThoseLongestInTheRoomArePreselectedForTheFirstMatch(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)

	for _, player := range []*laraveltest.Client{dana, noa, gil} {
		assertPlaying(t, player, code, "Dana", "Noa")
	}
}

func TestThoseWhoHaveWaitedLongestArePreselected(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)
	clients := map[string]*laraveltest.Client{"Dana": dana, "Noa": noa, "Gil": gil}

	for _, pair := range [][]string{{"Dana", "Noa"}, {"Dana", "Gil"}, {"Noa", "Gil"}, {"Dana", "Noa"}} {
		assertPlaying(t, dana, code, pair...)
		for _, nickname := range pair {
			setReady(clients[nickname], code).AssertValid()
		}
		start(dana, code).AssertValid()
		dana.Travel(time.Second)
		playToTheEnd(t, code, clients[pair[0]], clients[pair[1]])
		dana.Travel(time.Second)
	}
}

func TestSomeoneLetInDuringAMatchHasWaitedLongerThanThoseWhoPlayedIt(t *testing.T) {
	dana, noa, gil, code := lateArrival(t)
	dana.Travel(time.Second)
	joinRoom(gil, code, "Gil")
	answer(dana, code, requestPath(t, dana, code, "Gil"), accept).AssertValid()
	dana.Travel(time.Second)

	playToTheEnd(t, code, dana, noa)

	assertPlaying(t, dana, code, "Dana", "Gil")
}

func TestTheHostPicksWhoPlaysAndTheOthersWaitWithoutSeeingTheBoard(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)

	pick(t, dana, code, "Noa", "Gil").AssertRedirect("/rooms/" + code).AssertValid()

	for _, player := range []*laraveltest.Client{dana, noa, gil} {
		assertPlaying(t, player, code, "Noa", "Gil")
	}
	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	start(dana, code).AssertValid()

	dana.Get("/rooms/"+code).AssertProp("room.playing", true).AssertProp("room.match", nil)
	assertWaitingForTheNextMatch(t, dana, code, "Dana")
	for _, player := range []*laraveltest.Client{noa, gil} {
		match := matchIn(player, code)
		if match == nil {
			t.Fatal("want those picked to see the board")
		}
		var seated []string
		for _, other := range match.Players {
			seated = append(seated, other.Nickname)
		}
		slices.Sort(seated)
		if !slices.Equal(seated, []string{"Gil", "Noa"}) {
			t.Errorf("want Noa and Gil in the Match, got %q", seated)
		}
	}
}

func TestStartNeedsThosePickedToBeReadyAndNotTheOthers(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)
	eli := comeIn(t, dana, code, "Eli")
	pick(t, dana, code, "Gil", "Eli").AssertValid()

	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	assertStartRefused(dana, code, "Not everyone who plays is ready.")

	setReady(eli, code).AssertValid()
	unsetReady(noa, code).AssertValid()
	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", nil)
	start(dana, code).AssertValid()
}

func TestAPickThatLeavesAPlaceOpenMakesStartUnavailable(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)
	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	const short = "Pick 2 Players to play."

	pick(t, dana, code, "Gil").AssertValid()

	assertPlaying(t, noa, code, "Gil")
	dana.Get("/rooms/"+code).AssertProp("room.start_refusal", short)
	assertStartRefused(dana, code, short)

	pick(t, dana, code).AssertValid()
	assertPlaying(t, noa, code)

	pick(t, dana, code, "Gil", "Noa").AssertValid()
	assertPlaying(t, noa, code, "Noa", "Gil")
	start(dana, code).AssertValid()
}

func TestThePlaceOfAPickedPlayerWhoGoesFallsToTheOneWaitingLongest(t *testing.T) {
	dana, _, _, code := crowdedRoom(t)
	eli := comeIn(t, dana, code, "Eli")
	pick(t, dana, code, "Gil", "Eli").AssertValid()

	leave(t, eli, code, "Eli")

	assertPlaying(t, dana, code, "Dana", "Gil")
}

func TestSomeoneWhoComesInDoesNotTakeThePlaceOfOneWhoWasPicked(t *testing.T) {
	dana, _, _, code := crowdedRoom(t)
	pick(t, dana, code, "Noa", "Gil").AssertValid()

	comeIn(t, dana, code, "Eli")

	assertPlaying(t, dana, code, "Noa", "Gil")
}

func TestAPlaceTheHostLeftOpenStaysOpenWhenSomeoneComesIn(t *testing.T) {
	dana, noa, _, code := crowdedRoom(t)
	setReady(noa, code).AssertValid()
	// Noa is unticked, which leaves their place open.
	pick(t, dana, code, "Dana").AssertValid()

	comeIn(t, dana, code, "Eli")

	assertPlaying(t, dana, code, "Dana")
	assertStartRefused(dana, code, "Pick 2 Players to play.")
}

func TestSomeoneWhoComesInAfterAnOpenPlaceWasFilledIsLastInLine(t *testing.T) {
	dana, _, gil, code := crowdedRoom(t)
	pick(t, dana, code, "Dana").AssertValid()
	comeIn(t, dana, code, "Eli")
	pick(t, dana, code, "Dana", "Gil").AssertValid()

	leave(t, gil, code, "Gil")

	assertPlaying(t, dana, code, "Dana", "Noa")
}

func TestEveryonePlaysWhileTheGameTakesThemAll(t *testing.T) {
	dana, _, gil, code := crowdedRoom(t)
	pick(t, dana, code, "Gil").AssertValid()

	leave(t, gil, code, "Gil")

	assertPlaying(t, dana, code, "Dana", "Noa")
	// Nothing is left to pick, whatever a Lobby that hasn't caught up sends.
	pick(t, dana, code, "Noa").AssertValid()
	assertPlaying(t, dana, code, "Dana", "Noa")
}

func TestMorePlayersThanTheGameTakesCannotBePicked(t *testing.T) {
	dana, noa, _, code := crowdedRoom(t)

	pick(t, dana, code, "Dana", "Noa", "Gil").AssertInvalidMessage("pick", "Tic-Tac-Toe takes 2 Players.")

	assertPlaying(t, noa, code, "Dana", "Noa")
}

func TestOnlyTheHostPicksWhoPlays(t *testing.T) {
	dana, noa, _, code := crowdedRoom(t)
	form := placeIDs(t, dana, code, "Noa", "Gil")

	sendPick(noa, code, form).AssertInvalidMessage("pick", "Only the Host can pick who plays.")
	sendPick(dana.NewBrowser(), code, form).AssertInvalidMessage("pick", "You aren't in this Room.")

	assertPlaying(t, noa, code, "Dana", "Noa")
}

func TestNobodyIsPickedWhileAMatchIsPlayed(t *testing.T) {
	dana, noa, _, code := crowdedRoom(t)
	newMatch(t, dana, noa, code)

	pick(t, dana, code, "Noa", "Gil").AssertInvalidMessage("pick", "A Match is being played.")
}

func TestAPickHoldsForOneMatch(t *testing.T) {
	dana, noa, gil, code := crowdedRoom(t)
	pick(t, dana, code, "Noa", "Gil").AssertValid()
	setReady(noa, code).AssertValid()
	setReady(gil, code).AssertValid()
	start(dana, code).AssertValid()
	dana.Travel(time.Second)

	playToTheEnd(t, code, noa, gil)

	assertPlaying(t, dana, code, "Dana", "Noa")
}

func TestSwitchingGameDropsThePick(t *testing.T) {
	dana, _, _, code := crowdedRoom(t)
	pick(t, dana, code, "Noa", "Gil").AssertValid()

	switchGame(dana, code, "lowest-unique-number").AssertValid()
	assertPlaying(t, dana, code, "Dana", "Noa", "Gil")

	switchGame(dana, code, "tic-tac-toe").AssertValid()
	assertPlaying(t, dana, code, "Dana", "Noa")
}
