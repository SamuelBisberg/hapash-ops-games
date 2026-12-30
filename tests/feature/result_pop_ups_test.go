package feature_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// announced is one result as the Hub is given it, for a pop-up.
type announced struct {
	ID      int64    `json:"id"`
	Players []string `json:"players"`
	Did     string   `json:"did"`
}

func (a announced) String() string {
	players := slices.Sorted(slices.Values(a.Players))

	return strings.TrimSpace(strings.Join(players, "+") + " " + a.Did)
}

func results(player *laraveltest.Client) []announced {
	return player.Get("/").Prop[[]announced]("results")
}

// assertAnnounced checks what the Hub is given to announce, in the order the Matches ended.
func assertAnnounced(t *testing.T, player *laraveltest.Client, want ...string) {
	t.Helper()

	got := []string{}
	for _, result := range results(player) {
		got = append(got, result.String())
	}
	if !slices.Equal(got, want) {
		t.Errorf("want %q announced, got %q", want, got)
	}
}

// startsFirst is the Nickname of whoever has the first Turn of the running Match.
func startsFirst(t *testing.T, player *laraveltest.Client, code string) string {
	t.Helper()

	for _, seated := range matchIn(player, code).Players {
		if seated.Seat == 0 {
			return seated.Nickname
		}
	}
	t.Fatal("want a Player in seat 0")

	return ""
}

func TestTheHubIsGivenTheResultOfARoomMatch(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	assertAnnounced(t, gil)
	winner := startsFirst(t, dana, code)

	playOut(t, dana, noa, code)

	assertAnnounced(t, gil, winner+" won Tic-Tac-Toe")
}

// solveMemoryMatch starts a Memory Match on an unshuffled deck and turns over each pair in turn.
func solveMemoryMatch(player *laraveltest.Client) {
	player.Post("/memory-match", nil).AssertValid()
	for card := range 16 {
		flip(player, card).AssertValid()
	}
}

func TestTheHubIsGivenTheResultOfAMemoryMatch(t *testing.T) {
	gil := withAnUnshuffledDeck(tests.New(t))
	gil.Freeze()
	user := gil.Create(factories.User, func(u *models.User) { u.Name = "Noa" })

	noa := gil.NewBrowser().ActingAs(&user)
	solveMemoryMatch(noa)
	gil.Travel(time.Second)
	// A Guest is never asked for a Nickname to play alone.
	solveMemoryMatch(gil.NewBrowser())

	assertAnnounced(t, gil.NewBrowser(),
		"Noa finished Memory Match in 8 moves",
		"A Guest finished Memory Match in 8 moves")
}

func TestAbandonedMatchesAreNotAnnounced(t *testing.T) {
	dana, noa, code := timedRoom(t, 60, "none")
	newMatch(t, dana, noa, code)
	gil := dana.NewBrowser()

	// Starting a new Memory Match abandons the one before.
	alone := dana.NewBrowser()
	alone.Post("/memory-match", nil).AssertValid()
	alone.Post("/memory-match", nil).AssertValid()
	// A Room's Match is abandoned once all its Players have gone.
	gil.Travel(3 * time.Minute)

	assertAnnounced(t, gil)

	for _, game := range []string{"memory-match", "tic-tac-toe"} {
		gil.AssertDatabaseHas("matches", db.Values{"game_id": game, "status": "abandoned"})
	}
}

func TestAMatchPlayedInAHiddenRoomIsNotAnnounced(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	setListed(dana, code, false).AssertValid()

	playOut(t, dana, noa, code)

	assertAnnounced(t, gil)

	// Showing the Room afterwards doesn't give away what was played while it was hidden.
	setListed(dana, code, true).AssertValid()

	assertAnnounced(t, gil)
}

func TestAResultIsNotAnnouncedWhileItsRoomIsHidden(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	winner := startsFirst(t, dana, code)
	playOut(t, dana, noa, code)

	setListed(dana, code, false).AssertValid()

	assertAnnounced(t, gil)

	// It was played in the open, so it is news again once the Room is.
	setListed(dana, code, true).AssertValid()

	assertAnnounced(t, gil, winner+" won Tic-Tac-Toe")
}

// A Hub checks every 30 seconds, but a background tab may be slowed to every 10 minutes.
func TestAResultIsGivenToTheHubForAQuarterOfAnHour(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	playOut(t, dana, noa, code)

	gil.Travel(15*time.Minute - time.Second)
	if got := results(gil); len(got) != 1 {
		t.Errorf("want the result still given, got %v", got)
	}

	gil.Travel(time.Second)
	assertAnnounced(t, gil)
}

// drawOut plays the running Match to a full board on which nobody has a line.
func drawOut(t *testing.T, dana, noa *laraveltest.Client, code string) {
	t.Helper()

	first, second := dana, noa
	if startsFirst(t, dana, code) == "Noa" {
		first, second = noa, dana
	}
	for i, square := range []int{0, 1, 2, 4, 3, 5, 7, 6, 8} {
		take([]*laraveltest.Client{first, second}[i%2], code, square).AssertValid()
	}
}

func TestADrawNamesBothPlayers(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)

	drawOut(t, dana, noa, code)

	assertAnnounced(t, gil, "Dana+Noa drew at Tic-Tac-Toe")
}

// The Hub's browser announces each id once, so a Match has to keep its own.
func TestEachMatchIsGivenOnceUnderAnIDOfItsOwn(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	winner := startsFirst(t, dana, code)
	playOut(t, dana, noa, code)
	page := gil.Get("/")
	first := page.Prop[[]announced]("results")

	gil.Travel(time.Second)
	newMatch(t, dana, noa, code)
	drawOut(t, dana, noa, code)

	// What the Hub's check fetches...
	later := page.ReloadOnly("results").Prop[[]announced]("results")
	if len(first) != 1 || len(later) != 2 {
		t.Fatalf("want one result and then two, got %v and %v", first, later)
	}
	if later[0].ID != first[0].ID || later[1].ID == first[0].ID {
		t.Errorf("want each Match to keep an id of its own, got %d and then %d and %d",
			first[0].ID, later[0].ID, later[1].ID)
	}
	assertAnnounced(t, gil, winner+" won Tic-Tac-Toe", "Dana+Noa drew at Tic-Tac-Toe")
}

// Nothing runs on a timer, so it is the Hub's own check that finds the Turn has run out.
func TestAMatchThatTheHubFindsToBeOverIsAnnouncedAtOnce(t *testing.T) {
	dana, _, gil, code := liveRoom(t)
	first := startsFirst(t, dana, code)

	gil.Travel(30 * time.Second)

	other := map[string]string{"Dana": "Noa", "Noa": "Dana"}[first]
	assertAnnounced(t, gil, other+" won Tic-Tac-Toe")
}

func TestAResultCarriesNoRoomCodeAndNothingElse(t *testing.T) {
	dana, noa, gil, code := liveRoom(t)
	playOut(t, dana, noa, code)

	page := gil.Get("/")

	page.AssertDontSee(code)
	given := page.Prop[[]map[string]any]("results")
	assertKeys(t, given[0], "did", "id", "players")
}

// playLowestUnique plays a Match of the Room's three Players through these Rounds, each
// the picks of Dana, Noa and Gil, and returns what an onlooker is then given to announce.
func playLowestUnique(t *testing.T, rounds ...[]int) *laraveltest.Client {
	t.Helper()

	players, code := lowestUniqueRoom(t)
	startLowestUnique(players, code)
	onlooker := players[0].NewBrowser()
	assertAnnounced(t, onlooker)
	for _, picks := range rounds {
		pickAll(players, code, picks...)
	}

	return onlooker
}

func TestAWinOfLowestUniqueNumberIsAnnounced(t *testing.T) {
	onlooker := playLowestUnique(t, []int{2, 1, 3}, []int{2, 1, 3}, []int{9, 9, 9}, []int{9, 9, 9}, []int{9, 9, 9})

	assertAnnounced(t, onlooker, "Noa won Lowest Unique Number")
}

func TestASharedWinNamesEveryWinner(t *testing.T) {
	onlooker := playLowestUnique(t, []int{1, 2, 3}, []int{2, 1, 3}, []int{1, 2, 3}, []int{2, 1, 3}, []int{9, 9, 9})

	assertAnnounced(t, onlooker, "Dana+Noa won Lowest Unique Number")
}

func TestADrawOfMoreThanTwoNamesNobody(t *testing.T) {
	nobodyScores := []int{7, 7, 7}
	onlooker := playLowestUnique(t, nobodyScores, nobodyScores, nobodyScores, nobodyScores, nobodyScores)

	assertAnnounced(t, onlooker, "Lowest Unique Number ended in a draw")
}

// Those put out earlier have lost, so it is only the two put out at once who draw.
func TestADrawAfterSomeoneLeftNamesOnlyTheTwoWhoDrew(t *testing.T) {
	players, code := lowestUniqueRoom(t)
	dana := players[0]
	changeSettings(dana, code, 15, "lose").AssertValid()
	startLowestUnique(players, code)
	leave(t, players[2], code, "Gil").AssertValid()

	dana.Travel(15 * time.Second)

	assertAnnounced(t, dana.NewBrowser(), "Dana+Noa drew at Lowest Unique Number")
}

func TestAGuestsMemoryMatchIsAnnouncedUnderTheNicknameTheyWentBy(t *testing.T) {
	gil := withAnUnshuffledDeck(tests.New(t))
	createRoom(t, gil, "Gil")

	solveMemoryMatch(gil)

	assertAnnounced(t, gil.NewBrowser(), "Gil finished Memory Match in 8 moves")
}

func TestAGuestDoesNotPlayMemoryMatchUnderANicknameAnAccountHasTakenSince(t *testing.T) {
	gil := withAnUnshuffledDeck(tests.New(t))
	createRoom(t, gil, "Gil")
	gil.Create(factories.User, func(u *models.User) { u.Name = "gil" })

	solveMemoryMatch(gil)

	assertAnnounced(t, gil.NewBrowser(), "A Guest finished Memory Match in 8 moves")
}

func TestResultsAreAnnouncedInTheOrderTheMatchesEnded(t *testing.T) {
	gil := tests.New(t)
	finished := func(nickname string, moves int, ended time.Duration) {
		match := gil.Create(factories.Match, func(match *models.Match) {
			match.Status = models.MatchFinished
			match.EndedAt = new(gil.Now().Add(ended))
		})
		gil.Create(factories.MatchPlayer, func(player *models.MatchPlayer) {
			player.MatchID, player.Nickname, player.Score = match.ID, &nickname, &moves
		})
	}

	// The first to start was the last to end.
	finished("Noa", 9, -time.Minute)
	finished("Dana", 12, -2*time.Minute)

	assertAnnounced(t, gil, "Dana finished Memory Match in 12 moves", "Noa finished Memory Match in 9 moves")
}
